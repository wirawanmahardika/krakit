package tutorial

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"krakit-backend/internal/platform/storage"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

var nonAlnumSlug = regexp.MustCompile(`[^a-z0-9]+`)

type Service interface {
	GetOne(ctx context.Context, userID uint, tutorialID int, role string) (*Tutorial, error)
	GetMany(ctx context.Context, userID uint, stepID int) ([]Tutorial, error)
	AdminGetMany() ([]Tutorial, error)
	CreateOne(ctx context.Context, tutorial *Tutorial, thumbnail, video []byte) error
	Delete(ctx context.Context, tutorialID int) error
	Update(ctx context.Context, tutorialID int, tutorial *Tutorial, thumbnail, video []byte) error
}

type service struct {
	repo    Repository
	storage storage.BlobStorage
}

func NewService(repo Repository, blobStorage storage.BlobStorage) Service {
	return &service{
		repo:    repo,
		storage: blobStorage,
	}
}

func (s *service) GetOne(ctx context.Context, userID uint, tutorialID int, role string) (*Tutorial, error) {
	if role == "admin" {
		t, err := s.repo.FindByID(tutorialID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fiber.NewError(fiber.StatusNotFound, "Tutorial tidak ditemukan")
			}
			return nil, err
		}
		return t, nil
	}

	t, err := s.repo.FindByUserAndID(userID, tutorialID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "Tutorial tidak ditemukan")
		}
		return nil, err
	}

	urlThumbnail, err := s.storage.GetPresignedUrl(ctx, t.Thumbnail, time.Minute*5)
	if err != nil {
		return nil, err
	}

	urlVideo, err := s.storage.GetPresignedUrl(ctx, t.Video, time.Minute*5)
	if err != nil {
		return nil, err
	}

	t.Thumbnail = urlThumbnail
	t.Video = urlVideo

	return t, nil
}

func (s *service) GetMany(ctx context.Context, userID uint, stepID int) ([]Tutorial, error) {
	tutorials, err := s.repo.FindByUser(userID, stepID)
	if err != nil {
		return nil, err
	}

	if len(tutorials) == 0 {
		return tutorials, fiber.NewError(fiber.StatusNotFound, "Tutorial tidak ditemukan")
	}

	for i := range tutorials {
		tutorials[i].Thumbnail, err = s.storage.GetPresignedUrl(ctx, tutorials[i].Thumbnail, time.Minute*5)
		if err != nil {
			return nil, err
		}
	}

	return tutorials, nil
}

func (s *service) AdminGetMany() ([]Tutorial, error) {
	tutorials, err := s.repo.FindAllWithStep()
	if err != nil {
		return nil, err
	}
	if len(tutorials) == 0 {
		return tutorials, fiber.NewError(fiber.StatusNotFound, "Tutorial tidak ditemukan")
	}
	return tutorials, nil
}

func (s *service) CreateOne(ctx context.Context, tutorial *Tutorial, thumbnail, video []byte) error {
	thumbnailKey := buildMediaKey("thumbnail", tutorial.Name, ".png")
	videoKey := buildMediaKey("video", tutorial.Name, ".mp4")

	if err := s.storage.Upload(ctx, thumbnailKey, thumbnail); err != nil {
		return err
	}

	if err := s.storage.Upload(ctx, videoKey, video); err != nil {
		_ = s.storage.Delete(ctx, thumbnailKey)
		return err
	}

	tutorial.Thumbnail = thumbnailKey
	tutorial.Video = videoKey
	if err := s.repo.Create(tutorial); err != nil {
		_ = s.storage.Delete(ctx, thumbnailKey)
		_ = s.storage.Delete(ctx, videoKey)
		return err
	}

	return nil
}

func (s *service) Delete(ctx context.Context, tutorialID int) error {
	t, err := s.repo.FindMediaByID(tutorialID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "tutorial yang ingin dihapus tidak ditemukan")
		}
		return err
	}

	if err := s.repo.Delete(tutorialID); err != nil {
		return err
	}

	if t.Video != "" {
		if err := s.storage.Delete(ctx, t.Video); err != nil {
			log.Printf("warning: failed to delete video %q from storage: %v", t.Video, err)
		}
	}

	if t.Thumbnail != "" {
		if err := s.storage.Delete(ctx, t.Thumbnail); err != nil {
			log.Printf("warning: failed to delete thumbnail %q from storage: %v", t.Thumbnail, err)
		}
	}

	return nil
}

func (s *service) Update(ctx context.Context, tutorialID int, tutorial *Tutorial, thumbnail, video []byte) error {
	existing, err := s.repo.FindMediaByID(tutorialID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "tutorial yang ingin diupdate tidak ditemukan")
		}
		return err
	}

	mediaBaseName := tutorial.Name
	if strings.TrimSpace(mediaBaseName) == "" {
		mediaBaseName = existing.Name
	}

	var uploadedThumbnail, uploadedVideo string

	if thumbnail != nil {
		uploadedThumbnail = buildMediaKey("thumbnail", mediaBaseName, ".png")
		if err := s.storage.Upload(ctx, uploadedThumbnail, thumbnail); err != nil {
			return err
		}
		tutorial.Thumbnail = uploadedThumbnail
	}

	if video != nil {
		uploadedVideo = buildMediaKey("video", mediaBaseName, ".mp4")
		if err := s.storage.Upload(ctx, uploadedVideo, video); err != nil {
			if uploadedThumbnail != "" {
				_ = s.storage.Delete(ctx, uploadedThumbnail)
			}
			return err
		}
		tutorial.Video = uploadedVideo
	}

	if err := s.repo.Update(tutorialID, tutorial); err != nil {
		if uploadedThumbnail != "" {
			_ = s.storage.Delete(ctx, uploadedThumbnail)
		}
		if uploadedVideo != "" {
			_ = s.storage.Delete(ctx, uploadedVideo)
		}
		return err
	}

	if uploadedThumbnail != "" && existing.Thumbnail != "" && existing.Thumbnail != uploadedThumbnail {
		if err := s.storage.Delete(ctx, existing.Thumbnail); err != nil {
			log.Printf("warning: failed to delete old thumbnail %q: %v", existing.Thumbnail, err)
		}
	}

	if uploadedVideo != "" && existing.Video != "" && existing.Video != uploadedVideo {
		if err := s.storage.Delete(ctx, existing.Video); err != nil {
			log.Printf("warning: failed to delete old video %q: %v", existing.Video, err)
		}
	}

	return nil
}

// buildMediaKey produces a sanitized, collision-resistant storage key that fits within VARCHAR(100).
func buildMediaKey(prefix, rawName, ext string) string {
	slug := strings.Trim(nonAlnumSlug.ReplaceAllString(strings.ToLower(strings.TrimSpace(rawName)), "-"), "-")
	if slug == "" {
		slug = "media"
	}
	if len(slug) > 40 {
		slug = strings.TrimRight(slug[:40], "-")
	}
	return fmt.Sprintf("%s/%s-%s-%d%s", prefix, prefix, slug, time.Now().UnixMilli(), ext)
}

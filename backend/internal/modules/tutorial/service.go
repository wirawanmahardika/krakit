package tutorial

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"krakit-backend/internal/platform/storage"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

const presignConcurrencyLimit = 8

var nonAlnumSlug = regexp.MustCompile(`[^a-z0-9]+`)

type MediaUpload struct {
	Data []byte
	Ext  string
}

type Service interface {
	GetOne(ctx context.Context, userID uint, tutorialID int, role string) (*Tutorial, error)
	GetMany(ctx context.Context, userID uint, stepID int) ([]Tutorial, error)
	AdminGetMany() ([]Tutorial, error)
	CreateOne(ctx context.Context, tutorial *Tutorial, thumbnail, video *MediaUpload) error
	Delete(ctx context.Context, tutorialID int) error
	Update(ctx context.Context, tutorialID int, tutorial *Tutorial, thumbnail, video *MediaUpload) error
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

	var urlThumbnail, urlVideo string
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var signErr error
		urlThumbnail, signErr = s.storage.GetPresignedUrl(gctx, t.Thumbnail, 5*time.Minute)
		return signErr
	})
	g.Go(func() error {
		var signErr error
		urlVideo, signErr = s.storage.GetPresignedUrl(gctx, t.Video, 5*time.Minute)
		return signErr
	})
	if err := g.Wait(); err != nil {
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

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(presignConcurrencyLimit)
	for i := range tutorials {
		idx := i
		key := tutorials[i].Thumbnail
		g.Go(func() error {
			signed, signErr := s.storage.GetPresignedUrl(gctx, key, 5*time.Minute)
			if signErr != nil {
				return signErr
			}
			tutorials[idx].Thumbnail = signed
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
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

func (s *service) CreateOne(ctx context.Context, tutorial *Tutorial, thumbnail, video *MediaUpload) error {
	tutorial.Name = strings.TrimSpace(tutorial.Name)
	if tutorial.Name == "" || tutorial.IdStep == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "name dan id_step wajib diisi")
	}
	if thumbnail == nil || video == nil {
		return fiber.NewError(fiber.StatusBadRequest, "thumbnail dan video wajib diunggah")
	}

	thumbnailKey := buildMediaKey("thumbnail", tutorial.Name, normalizeExt(thumbnail.Ext, ".png"))
	videoKey := buildMediaKey("video", tutorial.Name, normalizeExt(video.Ext, ".mp4"))

	var thumbUploaded, videoUploaded atomic.Bool
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		if err := s.storage.Upload(gctx, thumbnailKey, thumbnail.Data); err != nil {
			return err
		}
		thumbUploaded.Store(true)
		return nil
	})
	g.Go(func() error {
		if err := s.storage.Upload(gctx, videoKey, video.Data); err != nil {
			return err
		}
		videoUploaded.Store(true)
		return nil
	})

	if err := g.Wait(); err != nil {
		cleanupCtx := context.WithoutCancel(ctx)
		if thumbUploaded.Load() {
			_ = s.storage.Delete(cleanupCtx, thumbnailKey)
		}
		if videoUploaded.Load() {
			_ = s.storage.Delete(cleanupCtx, videoKey)
		}
		return err
	}

	tutorial.Thumbnail = thumbnailKey
	tutorial.Video = videoKey
	if err := s.repo.Create(tutorial); err != nil {
		s.deleteKeysParallel(context.WithoutCancel(ctx), thumbnailKey, videoKey)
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

	s.deleteKeysParallel(ctx, t.Video, t.Thumbnail)
	return nil
}

func (s *service) Update(ctx context.Context, tutorialID int, tutorial *Tutorial, thumbnail, video *MediaUpload) error {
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

	var (
		uploadedThumbnail string
		uploadedVideo     string
		thumbUploaded     atomic.Bool
		videoUploaded     atomic.Bool
	)

	g, gctx := errgroup.WithContext(ctx)
	if thumbnail != nil {
		uploadedThumbnail = buildMediaKey("thumbnail", mediaBaseName, normalizeExt(thumbnail.Ext, ".png"))
		g.Go(func() error {
			if err := s.storage.Upload(gctx, uploadedThumbnail, thumbnail.Data); err != nil {
				return err
			}
			thumbUploaded.Store(true)
			return nil
		})
	}
	if video != nil {
		uploadedVideo = buildMediaKey("video", mediaBaseName, normalizeExt(video.Ext, ".mp4"))
		g.Go(func() error {
			if err := s.storage.Upload(gctx, uploadedVideo, video.Data); err != nil {
				return err
			}
			videoUploaded.Store(true)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		cleanupCtx := context.WithoutCancel(ctx)
		if thumbUploaded.Load() {
			_ = s.storage.Delete(cleanupCtx, uploadedThumbnail)
		}
		if videoUploaded.Load() {
			_ = s.storage.Delete(cleanupCtx, uploadedVideo)
		}
		return err
	}

	if uploadedThumbnail != "" {
		tutorial.Thumbnail = uploadedThumbnail
	}
	if uploadedVideo != "" {
		tutorial.Video = uploadedVideo
	}

	if err := s.repo.Update(tutorialID, tutorial); err != nil {
		s.deleteKeysParallel(context.WithoutCancel(ctx), uploadedThumbnail, uploadedVideo)
		return err
	}

	var toDelete []string
	if uploadedThumbnail != "" && existing.Thumbnail != "" && existing.Thumbnail != uploadedThumbnail {
		toDelete = append(toDelete, existing.Thumbnail)
	}
	if uploadedVideo != "" && existing.Video != "" && existing.Video != uploadedVideo {
		toDelete = append(toDelete, existing.Video)
	}
	s.deleteKeysParallel(ctx, toDelete...)

	return nil
}

func (s *service) deleteKeysParallel(ctx context.Context, keys ...string) {
	var wg sync.WaitGroup
	for _, key := range keys {
		if key == "" {
			continue
		}
		k := key
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.storage.Delete(ctx, k); err != nil {
				log.Printf("warning: failed to delete media %q from storage: %v", k, err)
			}
		}()
	}
	wg.Wait()
}

func normalizeExt(ext, fallback string) string {
	trimmed := strings.TrimSpace(ext)
	if trimmed == "" {
		return fallback
	}
	return trimmed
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

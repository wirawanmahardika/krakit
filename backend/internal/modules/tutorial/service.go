package tutorial

import (
	"errors"
	"krakit-backend/internal/platform/storage"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Service interface {
	GetOne(userID uint, tutorialID int, role string) (*Tutorial, error)
	GetMany(userID uint, stepID int) ([]Tutorial, error)
	AdminGetMany() ([]Tutorial, error)
	CreateOne(tutorial *Tutorial, thumbnail, video []byte) error
	Delete(tutorialID int) error
	Update(tutorialID int, tutorial *Tutorial, thumbnail, video []byte) error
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

func (s *service) GetOne(userID uint, tutorialID int, role string) (*Tutorial, error) {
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

	urlThumbnail, err := s.storage.GetPresignedUrl(t.Thumbnail, time.Minute*5)
	if err != nil {
		return nil, err
	}

	urlVideo, err := s.storage.GetPresignedUrl(t.Video, time.Minute*5)
	if err != nil {
		return nil, err
	}

	t.Thumbnail = urlThumbnail
	t.Video = urlVideo

	return t, nil
}

func (s *service) GetMany(userID uint, stepID int) ([]Tutorial, error) {
	tutorials, err := s.repo.FindByUser(userID, stepID)
	if err != nil {
		return nil, err
	}

	if len(tutorials) == 0 {
		return tutorials, fiber.NewError(fiber.StatusNotFound, "Tutorial tidak ditemukan")
	}

	for i := range tutorials {
		tutorials[i].Thumbnail, err = s.storage.GetPresignedUrl(tutorials[i].Thumbnail, time.Minute*5)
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

func (s *service) CreateOne(tutorial *Tutorial, thumbnail, video []byte) error {
	thumbnailName := "thumbnail/thumbnail-" + tutorial.Name + ".png"
	videoName := "video/video-" + tutorial.Name + ".mp4"

	if err := s.storage.Upload(thumbnailName, thumbnail); err != nil {
		return err
	}

	if err := s.storage.Upload(videoName, video); err != nil {
		return err
	}

	tutorial.Thumbnail = thumbnailName
	tutorial.Video = videoName
	return s.repo.Create(tutorial)
}

func (s *service) Delete(tutorialID int) error {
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

	if err := s.storage.Delete(t.Video); err != nil {
		return err
	}

	if err := s.storage.Delete(t.Thumbnail); err != nil {
		return err
	}

	return nil
}

func (s *service) Update(tutorialID int, tutorial *Tutorial, thumbnail, video []byte) error {
	existing, err := s.repo.FindMediaByID(tutorialID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "tutorial yang ingin dihapus tidak ditemukan")
		}
		return err
	}

	if thumbnail != nil {
		thumbnailName := "thumbnail/thumbnail-" + tutorial.Name + ".png"
		if err := s.storage.Delete(existing.Thumbnail); err != nil {
			return err
		}
		if err := s.storage.Upload(thumbnailName, thumbnail); err != nil {
			return err
		}
		tutorial.Thumbnail = thumbnailName
	}

	if video != nil {
		videoName := "video/video-" + tutorial.Name + ".mp4"
		if err := s.storage.Delete(existing.Video); err != nil {
			return err
		}
		if err := s.storage.Upload(videoName, video); err != nil {
			return err
		}
		tutorial.Video = videoName
	}

	return s.repo.Update(tutorialID, tutorial)
}

package service

import (
	"errors"
	"krakit-backend/model"
	"krakit-backend/storage"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type TutorialService interface {
	GetOne(id_user uint, id_tutorial int, role string) (*model.Tutorial, error)
	GetMany(id_user uint, id_step int) ([]model.Tutorial, error)
	AdminGetMany() ([]model.Tutorial, error)
	CreateOne(tutorial *model.Tutorial, thumbnail, video []byte) error
	Delete(id_tutorial int) error
	Update(id_tutorial int, tutorial *model.Tutorial, thumbnail, video []byte) error
}

func NewTutorialService(storage storage.BlobStorage, db *gorm.DB) TutorialService {
	return &TutorialServiceImpl{
		storage: storage,
		db:      db,
	}
}

type TutorialServiceImpl struct {
	storage storage.BlobStorage
	db      *gorm.DB
}

func (service *TutorialServiceImpl) GetOne(id_user uint, id_tutorial int, role string) (*model.Tutorial, error) {
	tutorial := new(model.Tutorial)

	if role == "admin" {
		if err := service.db.
			Where("id = ?", id_tutorial).
			Take(tutorial).
			Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return tutorial, fiber.NewError(404, "Tutorial tidak ditemukan")
			}
			return tutorial, err

		}
		return tutorial, nil
	}

	if err := service.db.
		Joins("JOIN steps on steps.id = tutorials.id_step").
		Where("steps.id_user = ? AND tutorials.id = ?", id_user, id_tutorial).
		Take(tutorial).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tutorial, fiber.NewError(404, "Tutorial tidak ditemukan")
		}
		return tutorial, err
	}

	urlThumbnail, err := service.storage.GetPresignedUrl(tutorial.Thumbnail, time.Minute*5)
	if err != nil {
		return tutorial, err
	}

	urlVideo, err := service.storage.GetPresignedUrl(tutorial.Video, time.Minute*5)
	if err != nil {
		return tutorial, err
	}

	tutorial.Thumbnail = urlThumbnail
	tutorial.Video = urlVideo

	return tutorial, nil
}

func (service *TutorialServiceImpl) GetMany(id_user uint, id_step int) ([]model.Tutorial, error) {
	var whereClause = "steps.id_user = ?"
	var args = []any{id_user}
	if id_step != -1 {
		whereClause += " AND steps.id = ?"
		args = append(args, id_step)
	}

	tutorials := []model.Tutorial{}
	if err := service.db.
		Joins("JOIN steps on steps.id = tutorials.id_step").
		Order("tutorials.created_at").
		Where(whereClause, args...).
		Find(&tutorials).
		Error; err != nil {
		return tutorials, err
	}

	if len(tutorials) == 0 {
		return tutorials, fiber.NewError(404, "Tutorial tidak ditemukan")
	}

	var err error
	for i := range tutorials {
		tutorials[i].Thumbnail, err = service.storage.GetPresignedUrl(tutorials[i].Thumbnail, time.Minute*5)
		if err != nil {
			return tutorials, err
		}
	}

	return tutorials, nil
}

func (service *TutorialServiceImpl) AdminGetMany() ([]model.Tutorial, error) {
	var tutorials []model.Tutorial
	if err := service.db.Preload("Step").Find(&tutorials).Error; err != nil {
		return tutorials, err
	} else if len(tutorials) == 0 {
		return tutorials, fiber.NewError(404, "Tutorial tidak ditemukan")
	}

	return tutorials, nil
}

func (service *TutorialServiceImpl) CreateOne(tutorial *model.Tutorial, thumbnail, video []byte) error {
	var (
		thumbnailName = "thumbnail/thumbnail-" + tutorial.Name + ".png"
		videoName     = "video/video-" + tutorial.Name + ".mp4"
	)
	if err := service.storage.Upload(thumbnailName, thumbnail); err != nil {
		return err
	}

	if err := service.storage.Upload(videoName, video); err != nil {
		return err
	}

	tutorial.Thumbnail = thumbnailName
	tutorial.Video = videoName
	return service.db.Create(tutorial).Error
}

func (service *TutorialServiceImpl) Delete(id_tutorial int) error {
	tutorial := new(model.Tutorial)
	if err := service.db.Select("thumbnail", "video").Take(tutorial, "id = ?", id_tutorial).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(404, "tutorial yang ingin dihapus tidak ditemukan")
		}
		return err
	}

	if err := service.db.Delete(&model.Tutorial{}, id_tutorial).Error; err != nil {
		return err
	}

	if err := service.storage.Delete(tutorial.Video); err != nil {
		return err
	}

	if err := service.storage.Delete(tutorial.Thumbnail); err != nil {
		return err
	}

	return nil
}

func (service *TutorialServiceImpl) Update(id_tutorial int, tutorial *model.Tutorial, thumbnail, video []byte) error {
	tutorialFromDB := new(model.Tutorial)
	if err := service.db.Select("thumbnail", "video").Take(tutorialFromDB, "id = ?", id_tutorial).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(404, "tutorial yang ingin dihapus tidak ditemukan")
		}
		return err
	}

	if thumbnail != nil {
		var thumbnailName = "thumbnail/thumbnail-" + tutorial.Name + ".png"
		if err := service.storage.Delete(tutorialFromDB.Thumbnail); err != nil {
			return err
		}
		if err := service.storage.Upload(thumbnailName, thumbnail); err != nil {
			return err
		}
		tutorial.Thumbnail = thumbnailName
	}

	if video != nil {
		var videoName = "video/video-" + tutorial.Name + ".mp4"
		if err := service.storage.Delete(tutorialFromDB.Video); err != nil {
			return err
		}
		if err := service.storage.Upload(videoName, video); err != nil {
			return err
		}
		tutorial.Video = videoName
	}

	return service.db.Model(&model.Tutorial{ID: uint(id_tutorial)}).Updates(tutorial).Error
}

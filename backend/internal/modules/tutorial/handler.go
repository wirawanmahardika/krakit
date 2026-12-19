package tutorial

import (
	"krakit-backend/internal/server/middleware"
	"krakit-backend/internal/server/request"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateOne(c fiber.Ctx) error {
	t := new(Tutorial)
	if err := c.Bind().Body(t); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak valid")
	}

	if t.IdStep == 0 {
		idStepInt, err := strconv.Atoi(c.FormValue("id_step"))
		if err != nil || idStepInt <= 0 {
			return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak valid")
		}
		t.IdStep = uint(idStepInt)
	}

	thumbnail, err := request.FileToBinary(c, "thumbnail")
	if err != nil {
		return err
	}
	video, err := request.FileToBinary(c, "video")
	if err != nil {
		return err
	}

	if err := h.service.CreateOne(c.Context(), t, thumbnail, video); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).SendString("Berhasil menambah tutorial")
}

func (h *Handler) GetOne(c fiber.Ctx) error {
	idTutorial, err := request.ParamInt(c, "id")
	if err != nil || idTutorial <= 0 {
		return fiber.NewError(fiber.StatusNotFound, "parameter tidak valid")
	}

	idUser := middleware.UserID(c)
	userRole := middleware.Role(c)

	t, err := h.service.GetOne(c.Context(), idUser, idTutorial, userRole)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data tutorial dengan id " + strconv.Itoa(idTutorial),
		"data":    t,
	})
}

func (h *Handler) GetMany(c fiber.Ctx) error {
	idStep := fiber.Query[int](c, "id_step", -1)
	idUser := middleware.UserID(c)

	tutorials, err := h.service.GetMany(c.Context(), idUser, idStep)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial",
		"data":    tutorials,
	})
}

func (h *Handler) AdminGetMany(c fiber.Ctx) error {
	tutorials, err := h.service.AdminGetMany()
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial",
		"data":    tutorials,
	})
}

func (h *Handler) Delete(c fiber.Ctx) error {
	idTutorial, err := request.ParamInt(c, "id_tutorial")
	if err != nil || idTutorial <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Parameter pada url tidak valid")
	}

	if err := h.service.Delete(c.Context(), idTutorial); err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus tutorial")
}

func (h *Handler) Update(c fiber.Ctx) error {
	idTutorial, err := request.ParamInt(c, "id")
	if err != nil || idTutorial <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Parameter pada url tidak valid")
	}

	t := new(Tutorial)
	if err := c.Bind().Body(t); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "request body tidak valid")
	}

	thumbnail, err := request.OptionalFileToBinary(c, "thumbnail")
	if err != nil {
		return err
	}
	video, err := request.OptionalFileToBinary(c, "video")
	if err != nil {
		return err
	}

	if err := h.service.Update(c.Context(), idTutorial, t, thumbnail, video); err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate tutorial")
}

package tutorial

import (
	"krakit-backend/internal/platform/httpx"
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

	idStep := c.FormValue("id_step")
	idStepInt, err := strconv.Atoi(idStep)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak valid")
	}

	t.IdStep = uint(idStepInt)
	thumbnail, err := httpx.FileToBinary(c, "thumbnail")
	if err != nil {
		return err
	}
	video, err := httpx.FileToBinary(c, "video")
	if err != nil {
		return err
	}

	if err := h.service.CreateOne(t, thumbnail, video); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).SendString("Berhasil menambah tutorial")
}

func (h *Handler) GetOne(c fiber.Ctx) error {
	idTutorial, err := httpx.ParamInt(c, "id")
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "parameter tidak valid")
	}

	idUser := httpx.GetUserID(c)
	userRole := httpx.GetRole(c)

	t, err := h.service.GetOne(idUser, idTutorial, userRole)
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
	idUser := httpx.GetUserID(c)

	tutorials, err := h.service.GetMany(idUser, idStep)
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
	idTutorial, err := httpx.ParamInt(c, "id_tutorial")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Parameter pada url tidak valid")
	}

	if err := h.service.Delete(idTutorial); err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus tutorial")
}

func (h *Handler) Update(c fiber.Ctx) error {
	idTutorial, err := httpx.ParamInt(c, "id")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Parameter pada url tidak valid")
	}

	t := new(Tutorial)
	if err := c.Bind().Body(t); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "request body tidak valid")
	}

	thumbnail, err := httpx.FileToBinary(c, "thumbnail")
	if err != nil && err.Error() != "Gagal mengambil file" {
		return err
	}
	video, err := httpx.FileToBinary(c, "video")
	if err != nil && err.Error() != "Gagal mengambil file" {
		return err
	}

	if err := h.service.Update(idTutorial, t, thumbnail, video); err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate tutorial")
}

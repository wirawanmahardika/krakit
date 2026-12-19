package request

import (
	"errors"
	"io"

	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"
)

func FileToBinary(c fiber.Ctx, key string) ([]byte, error) {
	fileHeader, err := c.FormFile(key)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal mengambil file")
	}

	multipartFile, err := fileHeader.Open()
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal membuka file")
	}
	defer multipartFile.Close()

	resultFile, err := io.ReadAll(multipartFile)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal membaca file")
	}

	return resultFile, nil
}

func OptionalFileToBinary(c fiber.Ctx, key string) ([]byte, error) {
	fileHeader, err := c.FormFile(key)
	if err != nil {
		if errors.Is(err, fasthttp.ErrMissingFile) {
			return nil, nil
		}
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal mengambil file")
	}

	multipartFile, err := fileHeader.Open()
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal membuka file")
	}
	defer multipartFile.Close()

	resultFile, err := io.ReadAll(multipartFile)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal membaca file")
	}

	return resultFile, nil
}

package helper

import (
	"io"

	"github.com/gofiber/fiber/v2"
)

func FileToBinary(c *fiber.Ctx, key string) ([]byte, error) {
	var resultFile []byte

	fileHeader, err := c.FormFile(key)
	if err != nil {
		return resultFile, fiber.NewError(400, "Gagal mengambil file")
	}

	multipartFile, err := fileHeader.Open()
	if err != nil {
		return resultFile, fiber.NewError(400, "Gagal membuka file")
	}
	defer multipartFile.Close()

	resultFile, err = io.ReadAll(multipartFile)
	if err != nil {
		return resultFile, fiber.NewError(400, "Gagal membaca file")
	}

	return resultFile, nil
}

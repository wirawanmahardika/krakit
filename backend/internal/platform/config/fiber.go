package config

import (
	"errors"
	"fmt"
	"krakit-backend/internal/platform/httpx"

	"github.com/gofiber/fiber/v3"
)

func NewFiberConfig() fiber.Config {
	return fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			fmt.Println(err.Error())
			if httpx.ErrorIsForeignKeyConstraintFail(err) {
				return c.Status(fiber.StatusBadRequest).SendString("Data masih memiliki relasi, tidak bisa dihapus")
			}

			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				return c.Status(fiberErr.Code).SendString(fiberErr.Message)
			}

			return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		},
	}
}

package config

import (
	"fmt"
	"krakit-backend/helper"

	"github.com/gofiber/fiber/v2"
)

var FiberConfig = fiber.Config{
	ErrorHandler: func(c *fiber.Ctx, err error) error {
		fmt.Println(err.Error())
		if helper.ErrorIsForeignKeyConstraintFail(err) {
			return c.Status(400).SendString("Data masih memiliki relasi, tidak bisa dihapus")
		}

		if e, ok := err.(*fiber.Error); ok {
			return c.Status(e.Code).SendString(e.Message)
		}

		return c.Status(500).SendString("Internal Server Error")
	},
}

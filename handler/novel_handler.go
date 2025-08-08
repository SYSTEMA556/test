package handler

import "github.com/gofiber/fiber/v2"

// POST /api/novels
func CreateNovel(c *fiber.Ctx) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "created (stub)",
	})
}

// GET /api/novels
func GetNovels(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"items": []string{}})
}

// GET /api/novels/:id
func GetNovelByID(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"id": c.Params("id")})
}

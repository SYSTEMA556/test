// handler/favorite.go
package handler

import (
	"github.com/gofiber/fiber/v2"
	// "github.com/go-redis/redis/v8"
)

func ToggleFavorite(c *fiber.Ctx) error {
  // Redis にキー (user:ID:novel:ID) を set/del
  return c.SendStatus(fiber.StatusOK)
}

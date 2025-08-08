// handler/moderation_handler.go
package handler

import (
  "github.com/gofiber/fiber/v2"
)

func Moderate(c *fiber.Ctx) error {
  _ = c.Params("id")
  body := struct{ Approve bool }{}
  if err := c.BodyParser(&body); err != nil {
    return c.Status(400).SendString("invalid request")
  }
  // DB 更新ロジック (approve フィールドを true/false にセット)
  return c.SendStatus(200)
}

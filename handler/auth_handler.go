// handler/auth_handler.go
package handler

import "github.com/gofiber/fiber/v2"

func Signup(c *fiber.Ctx) error {
  // ユーザー登録＋JWT発行ロジック
  return c.JSON(fiber.Map{"token": "dummy_token"})
}

func Signin(c *fiber.Ctx) error {
  // 認証情報検証＋JWT発行ロジック
  return c.JSON(fiber.Map{"token": "dummy_token"})
}

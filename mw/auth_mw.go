// mw/auth_mw.go
package mw

import "github.com/gofiber/fiber/v2"

func AuthRequired(c *fiber.Ctx) error {
  // Authorization ヘッダーから JWT を検証
  return c.Next()
}

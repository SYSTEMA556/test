// mw/ratelimit_mw.go
package mw

import "github.com/gofiber/fiber/v2"

func RateLimit(c *fiber.Ctx) error {
  // Redis やメモリでリクエスト履歴を管理
  return c.Next()
}

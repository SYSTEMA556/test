// handler/metrics_handler.go
package handler

import "github.com/gofiber/fiber/v2"

func Metrics(c *fiber.Ctx) error {
  data := map[string]int{
    "users":  123,  // 実際は DB クエリで取得
    "novels": 456,
  }
  return c.JSON(data)
}

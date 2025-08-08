package main

import (
	"log"
	"net/http"
	_ "net/http/pprof"
	"strings"

	"example.com/app/handler"
	"github.com/gofiber/fiber/v2"
)

func main() {
	go func() {
		log.Println("pprof → :6060")
		log.Fatal(http.ListenAndServe(":6060", nil))
	}()

	app := fiber.New()

	// ① 静的ファイル
	app.Static("/", "./dist") // Fiber公式のSPA例 :contentReference[oaicite:4]{index=4}

	// ② API
	api := app.Group("/api")
	api.Post("/novels", handler.CreateNovel)
	api.Get("/novels", handler.GetNovels)
	api.Get("/novels/:id", handler.GetNovelByID)

	// ③ SPAフォールバック
	app.Use(func(c *fiber.Ctx) error {
		if !strings.HasPrefix(c.Path(), "/api") { // v2 でも使える方法
			return c.SendFile("./dist/index.html") // “catch-all” 戦略 :contentReference[oaicite:5]{index=5}
		}
		return c.Next()
	})

	log.Fatal(app.Listen(":3000"))
}

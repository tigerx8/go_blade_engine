package main

import (
    "log"

    "github.com/gofiber/fiber/v2"
    "go_blade_engine/engine"
)

func main() {
    app := fiber.New(fiber.Config{
        Views: engine.NewBlade("../views", ".blade.html", "../cache"),
    })

    if err := app.Config().Views.Load(); err != nil {
        log.Fatal(err)
    }

    app.Get("/", func(c *fiber.Ctx) error {
        data := fiber.Map{
            "name":  "Tuấn",
            "age":   20,
            "items": []string{"One", "Two", "Three"},
        }
        return c.Render("home.blade.html", data)
    })

    log.Fatal(app.Listen(":3000"))
}

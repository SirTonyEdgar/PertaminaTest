package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	deliveryhttp "siakup-be-test-starter/module/announcement/delivery/http"
	"siakup-be-test-starter/module/announcement/repository/memory"
	"siakup-be-test-starter/module/announcement/usecase"
)

func main() {
	repo := memory.NewRepository()
	uc := usecase.NewUseCase(repo)
	handler := deliveryhttp.NewAnnouncementHandler(uc)

	app := fiber.New()
	handler.RegisterRoutes(app)

	log.Println("listening on :3000")
	if err := app.Listen(":3000"); err != nil {
		log.Fatal(err)
	}
}

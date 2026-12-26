package main

import (
	"github.com/gin-gonic/gin"

	"github.com/MRohithReddy/carolinas-photobooths/internal/middleware"
	"github.com/MRohithReddy/carolinas-photobooths/internal/photobooths"
)

func main() {
	r := gin.Default()
	r.Use(middleware.CORS())

	svc := photobooths.NewService()
	handler := photobooths.NewHandler(svc)

	r.GET("/api/contact", handler.GetContacts)
	r.POST("/api/contact", handler.CreateContact)
	r.PUT("/api/contact/:id", handler.UpdateContact)
	r.DELETE("/api/contact/:id", handler.DeleteContact)

	r.Run(":8080")
}

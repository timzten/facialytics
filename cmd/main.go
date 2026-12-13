package main

import (
	"face-recognition/internal/api"
	"face-recognition/internal/config"
	"face-recognition/internal/generated"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(api.AuthMiddleware())

	handler := &api.HandlerImpl{}

	generated.RegisterHandlers(r, handler)

	r.Run(fmt.Sprintf(":%s", config.GetEnv("FACIALYTICS_PORT", "8080")))
}

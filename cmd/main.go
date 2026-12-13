package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/timzten/facialytics/internal/api"
	"github.com/timzten/facialytics/internal/config"
	"github.com/timzten/facialytics/internal/generated"
)

func main() {
	r := gin.Default()
	r.Use(api.AuthMiddleware())

	handler := &api.HandlerImpl{}

	generated.RegisterHandlers(r, handler)

	r.Run(fmt.Sprintf(":%s", config.GetEnv("FACIALYTICS_PORT", "8080")))
}

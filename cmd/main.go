package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/timzten/facialytics/internal/api"
	"github.com/timzten/facialytics/internal/config"
	"github.com/timzten/facialytics/internal/core"
	"github.com/timzten/facialytics/internal/generated"
)

func main() {
	r := gin.Default()
	r.Use(api.AuthMiddleware())

	analyzer := core.NewAnalyzer()
	defer analyzer.Close()

	handler := api.NewHandler(analyzer)

	generated.RegisterHandlers(r, handler)

	if err := r.Run(fmt.Sprintf(":%s", config.GetEnv("FACIALYTICS_PORT", "8080"))); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

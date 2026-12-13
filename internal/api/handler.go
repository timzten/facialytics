package api

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/timzten/facialytics/internal/core"
)

type HandlerImpl struct {
	analyzer *core.Analyzer
}

func NewHandler(analyzer *core.Analyzer) *HandlerImpl {
	return &HandlerImpl{analyzer: analyzer}
}

func (h *HandlerImpl) PostAnalyzeImage(c *gin.Context) {
	fileHeader, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing or invalid 'image' file field in form-data"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		log.Printf("error opening uploaded file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Printf("error closing uploaded image: %v", err)
		}
	}()

	results, err := h.analyzer.Analyze(file)

	if err != nil {
		log.Printf("error analyzing image: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process image"})
		return
	}

	c.JSON(http.StatusOK, results)
}

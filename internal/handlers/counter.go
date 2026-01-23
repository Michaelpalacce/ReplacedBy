package handlers

import (
	"fmt"
	"net/http"

	"github.com/Michaelpalacce/ReplacedByAI/internal/services"
	"github.com/gin-gonic/gin"
)

type CounterHandler struct {
	Service *services.CounterService
}

// NewCounterHandler will instantiate a new UsersHandler given the CounterHandler
func NewCounterHandler(service *services.CounterService) *CounterHandler {
	return &CounterHandler{
		Service: service,
	}
}

func (h *CounterHandler) GetCounters(c *gin.Context) {
	counters, err := h.Service.GetCounters()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Errorf("error while trying to fetch counters: %w", err).Error()})
		return
	}

	c.JSON(http.StatusOK, counters)
}

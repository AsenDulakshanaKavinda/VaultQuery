package handlers

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
    db *sql.DB
}

func NewHealthHandler(db *sql.DB) *HealthHandler {
    return &HealthHandler{
        db: db,
    }
}

func (h *HealthHandler) Health(c *gin.Context) {}
func (h *HealthHandler) Readiness(c *gin.Context) {}
func (h *HealthHandler) Liveness(c *gin.Context) {}
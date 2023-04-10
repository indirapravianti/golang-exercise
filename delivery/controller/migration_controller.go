package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/indirapravianti/manager"
	"github.com/indirapravianti/model"
)

type MigrationController struct {
	router *gin.Engine
	infra  manager.InfraManager
}

func (m *MigrationController) migrationHandler(c *gin.Context) {
	err := m.infra.Migrate(
		&model.Fertilizer{},
		&model.Farmer{},
		&model.Plant{},
		&model.Fertilizer_Prices{},
		&model.Bill{},
		&model.BillDetails{},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"description": "Migration failed",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"description": "Migration successful",
	})
}

func NewMigrationController(r *gin.Engine, infra manager.InfraManager) *MigrationController {
	uc := &MigrationController{
		router: r,
		infra:  infra,
	}
	r.GET("/migration", uc.migrationHandler)

	return uc
}

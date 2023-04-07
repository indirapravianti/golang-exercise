package api

import (
	"github.com/gin-gonic/gin"
	"github.com/indirapravianti/delivery/api/response"
	"github.com/indirapravianti/model/dto"
)

type BaseApi struct{}

func (b *BaseApi) ParseRequestBody(c *gin.Context, payload interface{}) error {
	if err := c.ShouldBindJSON(payload); err != nil {
		return err
	}
	return nil
}

func (b *BaseApi) NewSuccessSingleResponse(c *gin.Context, data interface{}, description string) {
	response.SendSingleResponse(c, data, description)
}

func (b *BaseApi) NewSuccessPagedResponse(c *gin.Context, data []interface{}, description string, paging dto.Paging) {
	response.SendPagedResponse(c, data, description, paging)
}

func (b *BaseApi) NewFailedSingleResponse(c *gin.Context, code int, description string) {
	response.SendErrorResponse(c, code, description)
}

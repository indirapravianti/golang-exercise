package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/indirapravianti/model/dto"
)

func SendSingleResponse(c *gin.Context, data interface{}, description string) {
	c.JSON(http.StatusOK, &SingleResponse{
		Status: Status{
			Code:        http.StatusOK,
			Description: description,
		},
		Data: data,
	})
}

func SendPagedResponse(c *gin.Context, data []interface{}, description string, paging dto.Paging) {
	c.JSON(http.StatusOK, &PagedResponse{
		Status: Status{
			Code:        http.StatusOK,
			Description: description,
		},
		Data:   data,
		Paging: paging,
	})
}

func SendErrorResponse(c *gin.Context, code int, description string) {
	c.AbortWithStatusJSON(code, &Status{
		Code:        code,
		Description: description,
	})
}

package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/usecase"
	"github.com/indirapravianti/delivery/api"
)

type BillController struct {
	router  *gin.Engine
	useCase usecase.BillUseCase
	api.BaseApi
}

func (b *BillController) createHandler(c *gin.Context) {
	var payload model.Bill
	if err := b.ParseRequestBody(c, &payload); err != nil {
		b.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := b.useCase.Create(&payload); err != nil {
		b.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	b.NewSuccessSingleResponse(c, payload, "OK")
}

func (b *BillController) listHandler(c *gin.Context) {
	bills, err := b.useCase.FindAll()
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	var billInterface []interface{}
	for _, b := range bills {
		billInterface = append(billInterface, b)
	}
	b.NewSuccessPagedResponse(c, billInterface, "OK", dto.Paging{
		Page:        0,
		RowsPerPage: 0,
		TotalRows:   0,
		TotalPages:  0,
	})
}

func (b *BillController) getHandler(c *gin.Context) {
	id := c.Param("id")
	bill, err := b.useCase.FindById(id)
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	b.NewSuccessSingleResponse(c, bill, "OK")
}

func NewBillController(r *gin.Engine, useCase usecase.BillUseCase) *BillController {
	controller := &BillController{
		router:  r,
		useCase: useCase,
	}
	r.GET("/bill", controller.listHandler)
	r.GET("/bill/:id", controller.getHandler)
	r.POST("/bill", controller.createHandler)
	return controller
}

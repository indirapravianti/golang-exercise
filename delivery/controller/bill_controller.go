package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/indirapravianti/delivery/api"
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/usecase"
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
	if err := b.useCase.RegisterNewBill(&payload); err != nil {
		b.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	b.NewSuccessSingleResponse(c, payload, "OK")
}

func (b *BillController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
		return
	}

	order := c.DefaultQuery("order", "created_at")
	sort := c.DefaultQuery("sort", "desc")
	requestQueryParams := dto.RequestQueryParams{
		QueryParams: dto.QueryParams{
			Order: order,
			Sort:  sort,
		},
		PaginationParam: dto.PaginationParam{
			Page:  page,
			Limit: limit,
		},
	}
	bills, paging, err := b.useCase.Paging(requestQueryParams)

	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var billInterface []interface{}
	for _, v := range bills {
		billInterface = append(billInterface, v)
	}

	b.NewSuccessPagedResponse(c, billInterface, "ok", paging)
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

func (b *BillController) searchHandler(c *gin.Context) {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	month := c.Query("month")
	year := c.Query("year")
	filter := map[string]string{"month": month, "year" : year, "startDate" : startDate, "endDate" : endDate}
	bills, err := b.useCase.SearchBy(filter)
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	b.NewSuccessSingleResponse(c, bills, "ok")
}

func NewBillController(r *gin.Engine, useCase usecase.BillUseCase) *BillController {
	controller := &BillController{
		router:  r,
		useCase: useCase,
	}
	// r.GET("/transactions", controller.listHandler)
	r.GET("/transactions/:id", controller.getHandler)
	r.GET("/transactions", controller.searchHandler)
	r.POST("/transactions", controller.createHandler)
	return controller
}

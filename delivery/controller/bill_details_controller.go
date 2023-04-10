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

type BillDetailsController struct {
	router  *gin.Engine
	usecase usecase.BillDetailsUseCase
	api.BaseApi
}

func (bd *BillDetailsController) createHandler(c *gin.Context) {
	var payload model.BillDetails

	if err := bd.ParseRequestBody(c, &payload); err != nil {
		bd.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := bd.usecase.SaveData(&payload); err != nil {
		bd.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	bd.NewSuccessSingleResponse(c, payload, "ok")
}

func (bd *BillDetailsController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		bd.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "5"))
	if err != nil {
		bd.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
		return
	}

	order := c.DefaultQuery("order", "created_at")
	sort := c.DefaultQuery("sort", "asc")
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
	billDetails, paging, err := bd.usecase.Paging(requestQueryParams)

	if err != nil {
		bd.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var billDetailInterface []interface{}
	for _, bd := range billDetails {
		billDetailInterface = append(billDetailInterface, bd)
	}

	bd.NewSuccessPagedResponse(c, billDetailInterface, "ok", paging)
}

func (bd *BillDetailsController) getHandler(c *gin.Context) {
	id := c.Param("id")
	brand, err := bd.usecase.FindById(id)
	if err != nil {
		bd.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}

	bd.NewSuccessSingleResponse(c, brand, "ok")

}

func (bd *BillDetailsController) searchHandler(c *gin.Context) {
	name := c.Query("fertilizer_id")
	filter := map[string]interface{}{"fertilizer_id": name}
	fertilizerPrices, err := bd.usecase.SearchBy(filter)
	if err != nil {
		bd.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	bd.NewSuccessSingleResponse(c, fertilizerPrices, "ok")
}

func NewBillDetailsController(r *gin.Engine, usecase usecase.BillDetailsUseCase) *BillDetailsController {
	uc := &BillDetailsController{
		router:  r,
		usecase: usecase,
	}
	r.POST("/bill-details", uc.createHandler)
	r.GET("/bill-details", uc.listHandler)
	r.GET("/bill-details/:id", uc.getHandler)
	r.GET("/bill-details/search", uc.searchHandler)
	return uc
}

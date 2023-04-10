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

type FertilizerPricesController struct {
	router  *gin.Engine
	usecase usecase.FertilizerPriceUseCase
	api.BaseApi
}

func (f *FertilizerPricesController) createHandler(c *gin.Context) {
	var payload model.Fertilizer_Prices

	if err := f.ParseRequestBody(c, &payload); err != nil {
		f.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := f.usecase.SaveData(&payload); err != nil {
		f.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	f.NewSuccessSingleResponse(c, payload, "ok")
}

func (f *FertilizerPricesController) updateHandler(c *gin.Context) {
	var payload model.Fertilizer_Prices
	if err := f.ParseRequestBody(c, &payload); err != nil {
		f.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
	}

	if err := f.usecase.SaveData(&payload); err != nil {
		f.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}

	f.NewSuccessSingleResponse(c, payload, "ok")
}

func (f *FertilizerPricesController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "5"))
	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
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
	fertilizerPrices, paging, err := f.usecase.Paging(requestQueryParams)

	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var farmerInterface []interface{}
	for _, f := range fertilizerPrices {
		farmerInterface = append(farmerInterface, f)
	}

	f.NewSuccessPagedResponse(c, farmerInterface, "ok", paging)
}

func (f *FertilizerPricesController) getHandler(c *gin.Context) {
	id := c.Param("id")
	brand, err := f.usecase.FindById(id)
	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}

	f.NewSuccessSingleResponse(c, brand, "ok")

}

func (f *FertilizerPricesController) deleteHandler(c *gin.Context) {
	id := c.Param("id")
	err := f.usecase.DeleteData(id)
	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}
	c.String(http.StatusNoContent, "")
}

// func (f *FertilizerPricesController) searchHandler(c *gin.Context) {
// 	name := c.Query("fertilizer_id")
// 	filter := map[string]interface{}{"fertilizer_id": name}
// 	fertilizerPrices, err := f.usecase.SearchBy(filter)
// 	if err != nil {
// 		f.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
// 		return
// 	}
// 	f.NewSuccessSingleResponse(c, fertilizerPrices, "ok")
// }

func NewFertilizerPricesController(r *gin.Engine, usecase usecase.FertilizerPriceUseCase) *FertilizerPricesController {
	uc := &FertilizerPricesController{
		router:  r,
		usecase: usecase,
	}
	r.POST("/fertilizer-prices", uc.createHandler)
	r.GET("/fertilizer-prices", uc.listHandler)
	r.GET("/fertilizer-prices/:id", uc.getHandler)
	r.PUT("/fertilizer-prices", uc.updateHandler)
	r.DELETE("/fertilizer-prices/:id", uc.deleteHandler)
	// r.GET("/fertilizer-prices/search", uc.searchHandler)
	return uc
}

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

type FertilizerController struct {
	router  *gin.Engine
	usecase usecase.FertilizerUseCase
	fpUsecase usecase.FertilizerPriceUseCase
	api.BaseApi
}

func (fe *FertilizerController) createHandler(c *gin.Context) {
	var payload model.FertilizerRequest
	if err := fe.ParseRequestBody(c, &payload); err != nil {
		fe.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	newFertilizer := model.Fertilizer{
		Name:      payload.Name,
		Stock:     payload.Stock,
	}

	if err := fe.usecase.SaveData(&newFertilizer); err != nil {
		fe.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	newFertilizerPrice := model.Fertilizer_Prices{
		Price:        payload.Price,
		FertilizerID: newFertilizer.ID,
	}

	if err := fe.fpUsecase.SaveData(&newFertilizerPrice); err != nil {
		fe.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	fe.NewSuccessSingleResponse(c, payload, "ok")
}

func (fe *FertilizerController) updateHandler(c *gin.Context) {
	var payload model.Fertilizer
	if err := fe.ParseRequestBody(c, &payload); err != nil {
		fe.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
	}

	if err := fe.usecase.SaveData(&payload); err != nil {
		fe.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}

	fe.NewSuccessSingleResponse(c, payload, "ok")
}

func (fe *FertilizerController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		fe.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil {
		fe.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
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
	fertilizers, paging, err := fe.usecase.Paging(requestQueryParams)

	if err != nil {
		fe.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var fertilizerInterface []interface{}
	for _, fe := range fertilizers {
		fertilizerInterface = append(fertilizerInterface, fe)
	}

	fe.NewSuccessPagedResponse(c, fertilizerInterface, "ok", paging)
}

func (fe *FertilizerController) getHandler(c *gin.Context) {
	id := c.Param("id")
	fertilizer, err := fe.usecase.FindById(id)
	if err != nil {
		// response.SendErrorResponse(c, http.StatusNotFound, err.Error())
		fe.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}

	fe.NewSuccessSingleResponse(c, fertilizer, "ok")

}

func (fe *FertilizerController) deleteHandler(c *gin.Context) {
	id := c.Param("id")
	err := fe.usecase.DeleteData(id)
	if err != nil {
		fe.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}
	c.String(http.StatusNoContent, "")
}

func (fe *FertilizerController) searchHandler(c *gin.Context) {
	name := c.Query("name")
	filter := map[string]interface{}{"name": name}
	fertilizers, err := fe.usecase.SearchBy(filter)
	if err != nil {
		fe.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	fe.NewSuccessSingleResponse(c, fertilizers, "ok")
}

func NewFertilizerController(r *gin.Engine, usecase usecase.FertilizerUseCase, fpUsecase usecase.FertilizerPriceUseCase) *FertilizerController {
	uc := &FertilizerController{
		router:    r,
		usecase:   usecase,
		fpUsecase: fpUsecase,
		BaseApi:   api.BaseApi{},
	}
	r.POST("/fertilizers", uc.createHandler)
	r.GET("/fertilizers", uc.listHandler)
	r.GET("/fertilizers/:id", uc.getHandler)
	r.PUT("/fertilizers", uc.updateHandler)
	r.DELETE("/fertilizers/:id", uc.deleteHandler)
	r.GET("/fertilizers/search", uc.searchHandler)
	return uc
}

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

type PlantController struct {
	router  *gin.Engine
	usecase usecase.PlantUseCase
	api.BaseApi
}

func (p *PlantController) createHandler(c *gin.Context) {
	var payload model.Plant

	if err := p.ParseRequestBody(c, &payload); err != nil {
		p.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := p.usecase.SaveData(&payload); err != nil {
		p.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	p.NewSuccessSingleResponse(c, payload, "ok")
}

func (p *PlantController) updateHandler(c *gin.Context) {
	var payload model.Plant
	if err := p.ParseRequestBody(c, &payload); err != nil {
		p.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
	}

	if err := p.usecase.SaveData(&payload); err != nil {
		p.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}

	p.NewSuccessSingleResponse(c, payload, "ok")
}

func (p *PlantController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		p.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil {
		p.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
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
	customers, paging, err := p.usecase.Paging(requestQueryParams)

	if err != nil {
		p.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var customerInterface []interface{}
	for _, p := range customers {
		customerInterface = append(customerInterface, p)
	}

	p.NewSuccessPagedResponse(c, customerInterface, "ok", paging)
}

func (p *PlantController) getHandler(c *gin.Context) {
	id := c.Param("id")
	brand, err := p.usecase.FindById(id)
	if err != nil {
		p.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}

	p.NewSuccessSingleResponse(c, brand, "ok")

}

func (p *PlantController) deleteHandler(c *gin.Context) {
	id := c.Param("id")
	err := p.usecase.DeleteData(id)
	if err != nil {
		p.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}
	c.String(http.StatusNoContent, "")
}

func (p *PlantController) searchHandler(c *gin.Context) {
	name := c.Query("first_name")
	filter := map[string]interface{}{"first_name": name}
	customers, err := p.usecase.SearchBy(filter)
	if err != nil {
		p.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	p.NewSuccessSingleResponse(c, customers, "ok")
}

func NewPlantController(r *gin.Engine, usecase usecase.PlantUseCase) *PlantController {
	uc := &PlantController{
		router:  r,
		usecase: usecase,
	}
	r.POST("/plants", uc.createHandler)
	r.GET("/plants", uc.listHandler)
	r.GET("/plants/:id", uc.getHandler)
	r.PUT("/plants", uc.updateHandler)
	r.DELETE("/plants/:id", uc.deleteHandler)
	r.GET("/plants/search", uc.searchHandler)
	return uc
}

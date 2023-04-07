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

type FarmerController struct {
	router  *gin.Engine
	usecase usecase.FarmerUseCase
	api.BaseApi
}

func (f *FarmerController) createHandler(c *gin.Context) {
	var payload model.Farmer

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

func (f *FarmerController) updateHandler(c *gin.Context) {
	var payload model.Farmer
	if err := f.ParseRequestBody(c, &payload); err != nil {
		f.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
	}

	if err := f.usecase.SaveData(&payload); err != nil {
		f.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}

	f.NewSuccessSingleResponse(c, payload, "ok")
}

func (f *FarmerController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.Query("page"))
	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.Query("limit"))
	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
		return
	}

	order := c.Query("order")
	sort := c.Query("sort")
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
	brands, paging, err := f.usecase.Paging(requestQueryParams)

	// check if there's an error during saving (500) server's fault
	if err != nil {
		// c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error:": err.Error()})
		// response.SendErrorResponse(c, http.StatusInternalServerError, err.Error())
		f.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var brandInterface []interface{}
	for _, f := range brands {
		brandInterface = append(brandInterface, f)
	}

	f.NewSuccessPagedResponse(c, brandInterface, "ok", paging)
}

func (f *FarmerController) getHandler(c *gin.Context) {
	id := c.Param("id")
	brand, err := f.usecase.FindById(id)
	if err != nil {
		// response.SendErrorResponse(c, http.StatusNotFound, err.Error())
		f.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}

	f.NewSuccessSingleResponse(c, brand, "ok")

}

func (f *FarmerController) deleteHandler(c *gin.Context) {
	id := c.Param("id")
	err := f.usecase.DeleteData(id)
	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}
	c.String(http.StatusNoContent, "")
}

func (f *FarmerController) searchHandler(c *gin.Context) {
	name := c.Query("name")
	filter := map[string]interface{}{"name": name}
	brands, err := f.usecase.SearchBy(filter)
	if err != nil {
		f.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	f.NewSuccessSingleResponse(c, brands, "ok")
}

func NewFarmerController(r *gin.Engine, usecase usecase.FarmerUseCase) *FarmerController {
	uc := &FarmerController{
		router:  r,
		usecase: usecase,
	}
	r.POST("/farmers", uc.createHandler)
	r.GET("/farmers", uc.listHandler)
	r.GET("/farmers/:id", uc.getHandler)
	r.PUT("/farmers", uc.updateHandler)
	r.DELETE("/farmers/:id", uc.deleteHandler)
	r.GET("/farmers/search", uc.searchHandler)
	return uc
}

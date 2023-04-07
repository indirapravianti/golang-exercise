package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type VehicleController struct {
	router  *gin.Engine
	usecase usecase.VehicleUseCase
	api.BaseApi
}

func (v *VehicleController) createHandler(c *gin.Context) {
	var payload model.Vehicle

	if err := v.ParseRequestBody(c, &payload); err != nil {
		v.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := v.usecase.SaveData(&payload); err != nil {
		v.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	v.NewSuccessSingleResponse(c, payload, "ok")
}

func (v *VehicleController) updateHandler(c *gin.Context) {
	var payload model.Vehicle
	if err := v.ParseRequestBody(c, &payload); err != nil {
		v.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
	}

	if err := v.usecase.SaveData(&payload); err != nil {
		v.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}

	v.NewSuccessSingleResponse(c, payload, "ok")
}

func (v *VehicleController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		v.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil {
		v.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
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
	vehicles, paging, err := v.usecase.Paging(requestQueryParams)

	if err != nil {
		v.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var vehicleInterface []interface{}
	for _, v := range vehicles {
		vehicleInterface = append(vehicleInterface, v)
	}

	v.NewSuccessPagedResponse(c, vehicleInterface, "ok", paging)
}

func (v *VehicleController) getHandler(c *gin.Context) {
	id := c.Param("id")
	brand, err := v.usecase.FindById(id)
	if err != nil {
		// response.SendErrorResponse(c, http.StatusNotFound, err.Error())
		v.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}

	v.NewSuccessSingleResponse(c, brand, "ok")

}

func (v *VehicleController) deleteHandler(c *gin.Context) {
	id := c.Param("id")
	err := v.usecase.DeleteData(id)
	if err != nil {
		v.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}
	c.String(http.StatusNoContent, "")
}

func (v *VehicleController) searchHandler(c *gin.Context) {
	name := c.Query("model")
	filter := map[string]interface{}{"model": name}
	vehicles, err := v.usecase.SearchBy(filter)
	if err != nil {
		v.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	v.NewSuccessSingleResponse(c, vehicles, "ok")
}

func NewVehicleController(r *gin.Engine, usecase usecase.VehicleUseCase) *VehicleController {
	uc := &VehicleController{
		router:  r,
		usecase: usecase,
	}
	r.POST("/vehicles", uc.createHandler)
	r.GET("/vehicles", uc.listHandler)
	r.GET("/vehicles/:id", uc.getHandler)
	r.PUT("/vehicles", uc.updateHandler)
	r.DELETE("/vehicles/:id", uc.deleteHandler)
	r.GET("/vehicles/search", uc.searchHandler)
	return uc
}

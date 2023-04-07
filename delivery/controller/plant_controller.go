package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"indira.live/delivery/api"
	"indira.live/model"
	"indira.live/model/dto"
	"indira.live/usecase"
)

type CustomerController struct {
	router  *gin.Engine
	usecase usecase.CustomerUseCase
	api.BaseApi
}

func (ct *CustomerController) createHandler(c *gin.Context) {
	var payload model.Customer

	if err := ct.ParseRequestBody(c, &payload); err != nil {
		ct.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := ct.usecase.SaveData(&payload); err != nil {
		ct.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	ct.NewSuccessSingleResponse(c, payload, "ok")
}

func (ct *CustomerController) updateHandler(c *gin.Context) {
	var payload model.Customer
	if err := ct.ParseRequestBody(c, &payload); err != nil {
		ct.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
	}

	if err := ct.usecase.SaveData(&payload); err != nil {
		ct.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}

	ct.NewSuccessSingleResponse(c, payload, "ok")
}

func (ct *CustomerController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		ct.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil {
		ct.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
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
	customers, paging, err := ct.usecase.Paging(requestQueryParams)

	if err != nil {
		ct.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var customerInterface []interface{}
	for _, ct := range customers {
		customerInterface = append(customerInterface, ct)
	}

	ct.NewSuccessPagedResponse(c, customerInterface, "ok", paging)
}

func (ct *CustomerController) getHandler(c *gin.Context) {
	id := c.Param("id")
	brand, err := ct.usecase.FindById(id)
	if err != nil {
		ct.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}

	ct.NewSuccessSingleResponse(c, brand, "ok")

}

func (ct *CustomerController) deleteHandler(c *gin.Context) {
	id := c.Param("id")
	err := ct.usecase.DeleteData(id)
	if err != nil {
		ct.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}
	c.String(http.StatusNoContent, "")
}

func (ct *CustomerController) searchHandler(c *gin.Context) {
	name := c.Query("first_name")
	filter := map[string]interface{}{"first_name": name}
	customers, err := ct.usecase.SearchBy(filter)
	if err != nil {
		ct.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	ct.NewSuccessSingleResponse(c, customers, "ok")
}

func NewCustomerController(r *gin.Engine, usecase usecase.CustomerUseCase) *CustomerController {
	uc := &CustomerController{
		router:  r,
		usecase: usecase,
	}
	r.POST("/customers", uc.createHandler)
	r.GET("/customers", uc.listHandler)
	r.GET("/customers/:id", uc.getHandler)
	r.PUT("/customers", uc.updateHandler)
	r.DELETE("/customers/:id", uc.deleteHandler)
	r.GET("/customers/search", uc.searchHandler)
	return uc
}

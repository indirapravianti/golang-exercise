package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BrandController struct {
	router  *gin.Engine
	usecase usecase.BrandUseCase
	api.BaseApi
}

func (b *BrandController) createHandler(c *gin.Context) {
	var payload model.Brand

	if err := b.ParseRequestBody(c, &payload); err != nil {
		b.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := b.usecase.SaveData(&payload); err != nil {
		b.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	b.NewSuccessSingleResponse(c, payload, "ok")
}

func (b *BrandController) updateHandler(c *gin.Context) {
	var payload model.Brand
	// if err := c.ShouldBind(&payload); err != nil {
	if err := b.ParseRequestBody(c, &payload); err != nil {
		// abort with status does not need any return
		b.NewFailedSingleResponse(c, http.StatusBadRequest, err.Error())
	}

	if err := b.usecase.SaveData(&payload); err != nil {
		b.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}

	b.NewSuccessSingleResponse(c, payload, "ok")
}

func (b *BrandController) listHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.Query("page")) 
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid page number")
		return
	}

	limit, err := strconv.Atoi(c.Query("limit"))
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusBadRequest, "invalid limit number")
		return
	}

	order := c.Query("order")
	sort := c.Query("sort")
	requestQueryParams := dto.RequestQueryParams{
		QueryParams:     dto.QueryParams{
			Order: order,
			Sort:  sort,
		},
		PaginationParam: dto.PaginationParam{
			Page:   page,
			Limit:  limit,
		},
	}
	brands, paging, err := b.usecase.Paging(requestQueryParams)


	// check if there's an error during saving (500) server's fault
	if err != nil {
		// c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error:": err.Error()})
		// response.SendErrorResponse(c, http.StatusInternalServerError, err.Error())
		b.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var brandInterface []interface{}
	for _, b := range brands {
		brandInterface = append(brandInterface, b)
	}

	b.NewSuccessPagedResponse(c, brandInterface, "ok", paging)
}

func (b *BrandController) getHandler(c *gin.Context) {
	id := c.Param("id")
	brand, err := b.usecase.FindById(id)
	if err != nil {
		// response.SendErrorResponse(c, http.StatusNotFound, err.Error())
		b.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}

	b.NewSuccessSingleResponse(c, brand, "ok")

}

func (b *BrandController) deleteHandler(c *gin.Context) {
	id := c.Param("id")
	err := b.usecase.DeleteData(id)
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusInternalServerError, err.Error())
	}
	c.String(http.StatusNoContent, "")
}

func (b *BrandController) searchHandler(c *gin.Context) {
	name := c.Query("name")
	// name := c.DefaultQuery("name", "Honda")
	filter := map[string]interface{}{"name": name}
	brands, err := b.usecase.SearchBy(filter)
	if err != nil {
		b.NewFailedSingleResponse(c, http.StatusNotFound, err.Error())
		return
	}
	b.NewSuccessSingleResponse(c, brands, "ok")
}

func NewBrandController(r *gin.Engine, usecase usecase.BrandUseCase) *BrandController {
	uc := &BrandController{
		router:  r,
		usecase: usecase,
	}
	r.POST("/brands", uc.createHandler)
	r.GET("/brands", uc.listHandler)
	r.GET("/brands/:id", uc.getHandler)
	r.PUT("/brands", uc.updateHandler)
	r.DELETE("/brands/:id", uc.deleteHandler)
	r.GET("/brands/search", uc.searchHandler)
	return uc
}

package handler

import (
	"dhkr/internal/api/dto"
	"dhkr/internal/service"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CountHandler interface {
	GetCount(c *gin.Context)
	PutCount(c *gin.Context)
}

type countHandler struct {
	countService service.CountService
}

func NewCountHandler() CountHandler {
	return &countHandler{
		countService: service.NewCountService(),
	}
}

// @Summary		get count by id
// @Description	get count by id
// @Tags			count
// @Produce			json
// @Param        	id   path      int  true  "Count ID" minimum(1) maximum(7)
// @Success			200	{object}	dto.Count 						"OK"
// @Failure			500	{object}	dto.ResponseError				"Internal Server Error"
// @Failure			404	{object}	dto.ResponseError				"Not Found"
// @Failure			400	{object}	dto.ResponseError				"Not Found"
// @Router			/count/{id} [get]
func (h *countHandler) GetCount(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 || id > 7 {
		c.JSON(http.StatusBadRequest, dto.ResponseError{
			ErrorMessage: "Wrong param",
		})
		return
	}
	count, err := h.countService.GetCount(id)
	if err != nil {
		panic(fmt.Sprintf("could not get counts: %v", err))
	}

	c.JSON(http.StatusOK, count)
}

// @Summary		update count entries
// @Description	update count entries
// @Tags			count
// @Accept			json
// @Produce			json
// @Param        	id   path      int  true  "Count ID" minimum(1) maximum(7)
// @Success			200	{object}	dto.Count 						"OK"
// @Failure			500	{object}	dto.ResponseError				"Internal Server Error"
// @Failure			404	{object}	dto.ResponseError				"Not Found"
// @Failure			400	{object}	dto.ResponseError				"Not Found"
// @Router			/count/{id} [put]
func (h *countHandler) PutCount(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 || id > 7 {
		c.JSON(http.StatusBadRequest, dto.ResponseError{
			ErrorMessage: "Wrong param",
		})
		return
	}
	count, err := h.countService.PutCount(id)
	if err != nil {
		panic(fmt.Sprintf("could not get counts: %v", err))
	}

	c.JSON(http.StatusOK, count)
}

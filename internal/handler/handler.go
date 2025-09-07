package handler

import (
	"context"
	"net/http"
	"log"
	"time"
	"errors"

	"wbtest/internal/model"
	"wbtest/internal/services/getorder"

	"github.com/gin-gonic/gin"
)

const (
	internalServerErr = "internal server error"
	timeout = 1 * time.Second
)

type getOrderService interface {
	Call(ctx context.Context, uid string) (*model.Order, error)
}

type HandlerInterface interface {
	Ping(c *gin.Context)
	GetOrder(c *gin.Context)
}

type GetOrderRequest struct {
	UID string `uri:"uid" binding:"required"`
}

type Options struct {
	GetOrderService getOrderService
}

type Handler struct {
	getOrderService getOrderService
}

func New(o *Options) HandlerInterface {
	return &Handler{getOrderService: o.GetOrderService}
}

func (h *Handler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, "PONG")
}

func (h *Handler) GetOrder(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()

	var req GetOrderRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order, err := h.getOrderService.Call(ctx, req.UID)
	if err != nil {
		if errors.Is(err, getorder.NotFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Printf("handler.GetOrder(): %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": internalServerErr})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": order})
}

package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"wbtest/internal/model"
	"wbtest/internal/services/getorder"

	"github.com/gin-gonic/gin"
)

func TestHandler_GetOrder_Success(t *testing.T) {
	mockService := getorder.NewMock(&model.Order{OrderUID: "test-uid"}, nil)
	handler := &Handler{getOrderService: mockService}
	
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest("GET", "/order/test-uid", nil)
	ctx.Params = gin.Params{{Key: "uid", Value: "test-uid"}}
	
	handler.GetOrder(ctx)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHandler_GetOrder_BadRequest(t *testing.T) {
	mockService := getorder.NewMock(nil, nil)
	handler := &Handler{getOrderService: mockService}
	
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest("GET", "/order/", nil)
	
	handler.GetOrder(ctx)
	
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandler_GetOrder_NotFound(t *testing.T) {
	mockService := getorder.NewMock(nil, getorder.NotFoundErr)
	handler := &Handler{getOrderService: mockService}
	
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest("GET", "/order/not-found", nil)
	ctx.Params = gin.Params{{Key: "uid", Value: "not-found"}}
	
	handler.GetOrder(ctx)
	
	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestHandler_GetOrder_InternalError(t *testing.T) {
	mockService := getorder.NewMock(nil, errors.New("some internal error"))
	handler := &Handler{getOrderService: mockService}
	
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest("GET", "/order/error", nil)
	ctx.Params = gin.Params{{Key: "uid", Value: "error"}}
	
	handler.GetOrder(ctx)
	
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", w.Code)
	}
}
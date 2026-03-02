package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ApiResponse 통일된 API 응답 형식
// Java의 ResponseEntity<T> 같은 역할
type ApiResponse struct {
	Success bool   `json:"success"`         // 성공 여부
	Code    int    `json:"code"`            // HTTP 상태 코드
	Message string `json:"message"`         // 응답 메시지
	Data    any    `json:"data,omitempty"`  // 성공 시 데이터 (실패 시 생략)
	Error   string `json:"error,omitempty"` // 실패 시 에러 메시지 (성공 시 생략)
}

// --- 성공 응답 헬퍼 ---

// OK 200 성공 응답
func OK(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, ApiResponse{
		Success: true,
		Code:    http.StatusOK,
		Message: message,
		Data:    data,
	})
}

// Created 201 생성 성공 응답
func Created(c *gin.Context, message string, data any) {
	c.JSON(http.StatusCreated, ApiResponse{
		Success: true,
		Code:    http.StatusCreated,
		Message: message,
		Data:    data,
	})
}

// --- 에러 응답 헬퍼 ---

// BadRequest 400 잘못된 요청
func BadRequest(c *gin.Context, errMsg string) {
	c.JSON(http.StatusBadRequest, ApiResponse{
		Success: false,
		Code:    http.StatusBadRequest,
		Message: "잘못된 요청",
		Error:   errMsg,
	})
}

// Unauthorized 401 인증 실패
func Unauthorized(c *gin.Context, errMsg string) {
	c.JSON(http.StatusUnauthorized, ApiResponse{
		Success: false,
		Code:    http.StatusUnauthorized,
		Message: "인증 실패",
		Error:   errMsg,
	})
}

// Conflict 409 충돌
func Conflict(c *gin.Context, errMsg string) {
	c.JSON(http.StatusConflict, ApiResponse{
		Success: false,
		Code:    http.StatusConflict,
		Message: "충돌",
		Error:   errMsg,
	})
}

// Forbidden 403 권한 없음
func Forbidden(c *gin.Context, errMsg string) {
	c.JSON(http.StatusForbidden, ApiResponse{
		Success: false,
		Code:    http.StatusForbidden,
		Message: "권한 없음",
		Error:   errMsg,
	})
}

// NotFound 404 찾을 수 없음
func NotFound(c *gin.Context, errMsg string) {
	c.JSON(http.StatusNotFound, ApiResponse{
		Success: false,
		Code:    http.StatusNotFound,
		Message: "찾을 수 없음",
		Error:   errMsg,
	})
}

// InternalError 500 서버 에러
func InternalError(c *gin.Context, errMsg string) {
	c.JSON(http.StatusInternalServerError, ApiResponse{
		Success: false,
		Code:    http.StatusInternalServerError,
		Message: "서버 오류",
		Error:   errMsg,
	})
}

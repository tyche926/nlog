// Package respond 统一 JSON 响应格式：
// {"code":0,"msg":"success","data":{},"request_id":"..."}
package respond

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/pkg/errcode"
)

type R struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	Data      any    `json:"data"`
	RequestID string `json:"request_id,omitempty"`
}

func requestID(c *gin.Context) string { return c.GetString("request_id") }

// OK 返回 200 成功响应。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, R{Code: 0, Msg: "success", Data: data, RequestID: requestID(c)})
}

// Created 返回 201 成功响应。
func Created(c *gin.Context, msg string, data any) {
	c.JSON(http.StatusCreated, R{Code: 0, Msg: msg, Data: data, RequestID: requestID(c)})
}

// OKWithMsg 返回 200 成功响应（自定义 msg）。
func OKWithMsg(c *gin.Context, msg string, data any) {
	c.JSON(http.StatusOK, R{Code: 0, Msg: msg, Data: data, RequestID: requestID(c)})
}

// Fail 输出错误响应。service 层错误统一为 *errcode.Error，其他错误按 500 处理。
func Fail(c *gin.Context, err error) {
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		ec = errcode.ErrInternal
	}
	c.JSON(ec.HTTP, R{Code: ec.Code, Msg: ec.Msg, Data: ec.Data, RequestID: requestID(c)})
}

// FailAccepted 202 异步任务响应。
func FailAccepted(c *gin.Context, msg string, data any) {
	c.JSON(http.StatusAccepted, R{Code: 0, Msg: msg, Data: data, RequestID: requestID(c)})
}

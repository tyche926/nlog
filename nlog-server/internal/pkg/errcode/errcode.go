// Package errcode 定义统一业务错误码。
// 每个错误携带 HTTP 状态码与业务 code，service 层返回 *Error，由 respond 统一输出。
package errcode

import "fmt"

type Error struct {
	HTTP int    // HTTP 状态码
	Code int    // 业务码（与 HTTP 状态码保持一致）
	Msg  string // 用户可读提示
	Data any    // 附加数据（如部分失败的明细）
}

func (e *Error) Error() string { return e.Msg }

func New(httpStatus, code int, msg string) *Error {
	return &Error{HTTP: httpStatus, Code: code, Msg: msg}
}

// WithData 返回携带附加数据的同型错误（不修改原错误）。
func WithData(e *Error, data any) *Error {
	cp := *e
	cp.Data = data
	return &cp
}

func BadRequest(format string, a ...any) *Error {
	return New(400, 400, fmt.Sprintf(format, a...))
}

func Unauthorized(format string, a ...any) *Error {
	return New(401, 401, fmt.Sprintf(format, a...))
}

func Forbidden(format string, a ...any) *Error {
	return New(403, 403, fmt.Sprintf(format, a...))
}

func NotFound(format string, a ...any) *Error {
	return New(404, 404, fmt.Sprintf(format, a...))
}

func Conflict(format string, a ...any) *Error {
	return New(409, 409, fmt.Sprintf(format, a...))
}

func Locked(format string, a ...any) *Error {
	return New(423, 423, fmt.Sprintf(format, a...))
}

func TooMany(format string, a ...any) *Error {
	return New(429, 429, fmt.Sprintf(format, a...))
}

func Internal(format string, a ...any) *Error {
	return New(500, 500, fmt.Sprintf(format, a...))
}

func NotImplemented(format string, a ...any) *Error {
	return New(501, 501, fmt.Sprintf(format, a...))
}

// 预定义通用错误
var (
	ErrUnauthorized   = Unauthorized("未登录或Token已过期")
	ErrTokenInvalid   = Unauthorized("Token无效或已过期")
	ErrSessionExpired = Unauthorized("该设备已在其他位置登录")
	ErrInternal       = Internal("服务器繁忙，请稍后重试")
)

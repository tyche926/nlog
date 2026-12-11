package controller

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/respond"
)

// failBind 参数校验失败统一 400，提示首个校验失败的参数。
func failBind(c *gin.Context, err error) {
	msg := "参数错误"
	var valErrs validator.ValidationErrors
	if errorsAs(err, &valErrs) && len(valErrs) > 0 {
		e := valErrs[0]
		msg = fmt.Sprintf("参数 %s 校验失败（%s）", strings.ToLower(e.Field()), e.Tag())
	}
	respond.Fail(c, errcode.BadRequest("%s", msg))
}

// errorsAs 避免直接依赖 errors 包名冲突的小封装。
func errorsAs(err error, target *validator.ValidationErrors) bool {
	if ve, ok := err.(validator.ValidationErrors); ok {
		*target = ve
		return true
	}
	return false
}

// Package errors 业务错误：统一到 oekit/pkg/errors 的 BizError 载体。
// 同一进程只此一套 BizError；handler 可用 mw.Fail 出口。
package errors

import (
	ektErrors "github.com/oekit/pkg/errors"
)

// 业务码与前端信封兼容（保持 1001 系）；HTTP 状态显式写入 BizError.HTTPCode。
const (
	CodeSuccess            = 0
	CodeBadRequest         = 1001
	CodeUnauthorized       = 1002
	CodeForbidden          = 1003
	CodeNotFound           = 1004
	CodeConflict           = 1005
	CodeInternalError      = 1006
	CodeServiceUnavailable = 1007
	CodeDBError            = 1008

	CodeTemplateNotFound    = 2001
	CodeTemplateCloneFailed = 2002
	CodeGenerateFailed      = 2003
	CodeTaskNotFound        = 2004
)

var codeMessages = map[int]string{
	CodeSuccess:             "success",
	CodeBadRequest:          "bad request",
	CodeUnauthorized:        "unauthorized",
	CodeForbidden:           "forbidden",
	CodeNotFound:            "not found",
	CodeConflict:            "conflict",
	CodeInternalError:       "internal server error",
	CodeServiceUnavailable:  "service unavailable",
	CodeDBError:             "database error",
	CodeTemplateNotFound:    "template not found",
	CodeTemplateCloneFailed: "template clone failed",
	CodeGenerateFailed:      "generate failed",
	CodeTaskNotFound:        "task not found",
}

// AppError 兼容别名 → oekit BizError。
type AppError = ektErrors.BizError

// New 创建业务错误（HTTPCode 按 code 常识映射）。
func New(code int, message string) *ektErrors.BizError {
	return ektErrors.NewBizErrorWithStatus(code, httpFromCode(code), message)
}

// Wrap 包装底层错误。
func Wrap(code int, message string, cause error) *ektErrors.BizError {
	return ektErrors.WrapBizErrorWithStatus(code, httpFromCode(code), message, cause)
}

func GetMessage(code int) string {
	if msg, ok := codeMessages[code]; ok {
		return msg
	}
	return "unknown error"
}

func BadRequest(message string) *ektErrors.BizError {
	if message == "" {
		message = GetMessage(CodeBadRequest)
	}
	return ektErrors.NewBizErrorWithStatus(CodeBadRequest, 400, message)
}

func Unauthorized(message string) *ektErrors.BizError {
	if message == "" {
		message = GetMessage(CodeUnauthorized)
	}
	return ektErrors.NewBizErrorWithStatus(CodeUnauthorized, 401, message)
}

func Forbidden(message string) *ektErrors.BizError {
	if message == "" {
		message = GetMessage(CodeForbidden)
	}
	return ektErrors.NewBizErrorWithStatus(CodeForbidden, 403, message)
}

func NotFound(message string) *ektErrors.BizError {
	if message == "" {
		message = GetMessage(CodeNotFound)
	}
	return ektErrors.NewBizErrorWithStatus(CodeNotFound, 404, message)
}

func Conflict(message string) *ektErrors.BizError {
	if message == "" {
		message = GetMessage(CodeConflict)
	}
	return ektErrors.NewBizErrorWithStatus(CodeConflict, 409, message)
}

func InternalError(message string) *ektErrors.BizError {
	if message == "" {
		message = GetMessage(CodeInternalError)
	}
	return ektErrors.NewBizErrorWithStatus(CodeInternalError, 500, message)
}

func DBError(message string) *ektErrors.BizError {
	if message == "" {
		message = GetMessage(CodeDBError)
	}
	return ektErrors.NewBizErrorWithStatus(CodeDBError, 500, message)
}

// IsAppError 是否业务错误。
func IsAppError(err error) bool {
	_, ok := ektErrors.AsBizError(err)
	return ok
}

// GetErrorCode 取业务码；非 BizError 返回 500。
func GetErrorCode(err error) int {
	if biz, ok := ektErrors.AsBizError(err); ok {
		return biz.BizCode
	}
	return CodeInternalError
}

func httpFromCode(code int) int {
	switch code {
	case CodeBadRequest:
		return 400
	case CodeUnauthorized:
		return 401
	case CodeForbidden:
		return 403
	case CodeNotFound, CodeTemplateNotFound, CodeTaskNotFound:
		return 404
	case CodeConflict:
		return 409
	case CodeServiceUnavailable:
		return 503
	case CodeSuccess:
		return 200
	default:
		return 500
	}
}

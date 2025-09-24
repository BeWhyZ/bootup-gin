package codes

import (
	"example.com/pkg/go-kit/errorx"
)

// ErrCodeDefault is the default error code.It's used when the error code is not set.
const ErrCodeDefault errorx.ErrorCode = 0

// Lesson error codes
const (
	ErrLessonNotFound errorx.ErrorCode = iota + 110001

	// ErrLessonNotFinished - 400: Lesson not finished.
	ErrLessonNotFinished

	// ErrLessonNotFinished - 403: Lesson is blocked.
	ErrLessonIsBlocked

	// ErrLessonIsDeprecated - 400: Lesson is deprecated.
	ErrLessonIsDeprecated
	ErrUnitNotFound
)

// Part error codes
const (
	ErrPartNotFound errorx.ErrorCode = iota + 110101
	ErrPartNotFinished
	ErrSurveyPartNotFound
)

const (
	ErrGroupNotFound errorx.ErrorCode = iota + 110201
	ErrGroupNotFinished
	ErrGroupQuestionNotFound
	ErrUserHasNotPurchased
	ErrGroupPageNotFound
	ErrQuestionNotFound
)

const (
	ErrLlmUnknown errorx.ErrorCode = iota + 110301
	// ErrLlmRetry - 500: LLM need retry.
	ErrLlmRetry
)

const (
	// ErrCourseRightExpired - 403: Course right expired.
	ErrCourseRightExpired errorx.ErrorCode = iota + 110401
	// system ErrPanic program panic
	ErrPanic
)

func init() {
	errorx.RegisterHTTP(ErrLessonNotFound, 404, "课程未找到")
	errorx.RegisterHTTP(ErrUnitNotFound, 404, "单元未找到")

	errorx.RegisterHTTP(ErrPartNotFound, 404, "章节未找到")
	errorx.RegisterHTTP(ErrPartNotFinished, 400, "章节未完成")
	errorx.RegisterHTTP(ErrGroupPageNotFound, 400, "分组页面未找到")

	errorx.RegisterHTTP(ErrGroupNotFound, 404, "分组未找到")
	errorx.RegisterHTTP(ErrGroupNotFinished, 400, "分组未完成")
	errorx.RegisterHTTP(ErrGroupQuestionNotFound, 404, "分组问题未找到")
	errorx.RegisterHTTP(ErrLessonNotFinished, 400, "课程未完成")
	errorx.RegisterHTTP(ErrLessonIsDeprecated, 400, "课程已废弃")
	errorx.RegisterHTTP(ErrLessonIsBlocked, 403, "无权限访问")
	errorx.RegisterHTTP(ErrUserHasNotPurchased, 403, "需要购买课程才可访问")
	errorx.RegisterHTTP(ErrCourseRightExpired, 403, "课程权限已过期")
	errorx.RegisterHTTP(ErrLlmUnknown, 500, "未知错误")
	errorx.RegisterHTTP(ErrPanic, 500, "程序异常")
	errorx.RegisterHTTP(ErrQuestionNotFound, 404, "问题未找到")
	errorx.RegisterHTTP(ErrSurveyPartNotFound, 404, "问卷章节未找到")

	errorx.RegisterHTTPForce(errorx.ErrSuccess, 200, "成功")
	errorx.RegisterHTTPForce(errorx.ErrUnknown, 500, "未知错误")
	errorx.RegisterHTTPForce(errorx.ErrBind, 400, "请求体绑定到结构体时发生错误")
	errorx.RegisterHTTPForce(errorx.ErrValidation, 400, "验证失败")
	errorx.RegisterHTTPForce(errorx.ErrTokenInvalid, 401, "令牌无效")
	errorx.RegisterHTTPForce(errorx.ErrPageNotFound, 404, "页面未找到")
	errorx.RegisterHTTPForce(errorx.ErrDatabase, 500, "数据库错误")
	errorx.RegisterHTTPForce(errorx.ErrEncrypt, 401, "用户密码加密时发生错误")
	errorx.RegisterHTTPForce(errorx.ErrSignatureInvalid, 401, "签名无效")
	errorx.RegisterHTTPForce(errorx.ErrExpired, 401, "令牌已过期")
	errorx.RegisterHTTPForce(errorx.ErrInvalidAuthHeader, 401, "无效的授权头")
	errorx.RegisterHTTPForce(errorx.ErrMissingHeader, 401, "`Authorization` 头为空")
	errorx.RegisterHTTPForce(errorx.ErrPasswordIncorrect, 401, "密码错误")
	errorx.RegisterHTTPForce(errorx.ErrPermissionDenied, 403, "无权限访问")
	errorx.RegisterHTTPForce(errorx.ErrEncodingFailed, 500, "数据编码失败")
	errorx.RegisterHTTPForce(errorx.ErrDecodingFailed, 500, "数据解码失败")
	errorx.RegisterHTTPForce(errorx.ErrInvalidJSON, 500, "无效的 JSON 数据")
	errorx.RegisterHTTPForce(errorx.ErrEncodingJSON, 500, "JSON 数据无法编码")
	errorx.RegisterHTTPForce(errorx.ErrDecodingJSON, 500, "JSON 数据无法解码")
	errorx.RegisterHTTPForce(errorx.ErrInvalidYaml, 500, "无效的 YAML 数据")
	errorx.RegisterHTTPForce(errorx.ErrResourceNotFound, 500, "处理过程中所需的资源未找到")
	errorx.RegisterHTTPForce(errorx.ErrDatabaseNoRowAffected, 503, "更新或删除操作未影响任何行")
}

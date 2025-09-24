package http

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"example.com/pkg/go-kit/errorx"
)

// Response defines project response format which in marmotedu organization.
// swagger:model Response
type Response struct {
	// Code 业务错误码
	// 110001: ErrLessonNotFound - 404, lesson not found.
	Code      errorx.ErrorCode `json:"code" validate:"required"`
	Message   string           `json:"message,omitempty"`
	Reference string           `json:"ref,omitempty"`
	Data      interface{}      `json:"data,omitempty"`
}

// MarshalJSON 自定义JSON序列化方法
// 当Data字段是proto.Message时，使用protojson进行序列化
func (r Response) MarshalJSON() ([]byte, error) {
	// 创建一个临时结构体，用于自定义序列化
	type ResponseAlias Response

	// 检查Data是否为proto.Message
	if r.Data != nil {
		if protoMsg, ok := r.Data.(proto.Message); ok {
			// 使用protojson序列化proto.Message
			protoData, err := ConvertPbjsonToMap(protoMsg)
			if err != nil {
				return nil, err
			}

			// 创建新的Response结构体，使用解析后的proto数据
			responseWithProto := ResponseAlias{
				Code:      r.Code,
				Message:   r.Message,
				Reference: r.Reference,
				Data:      protoData,
			}

			return json.Marshal(responseWithProto)
		}
	}

	// 如果不是proto.Message，使用默认的JSON序列化
	return json.Marshal(ResponseAlias(r))
}

func ConvertPbjsonToMap(pb proto.Message) (any, error) {
	marshaler := protojson.MarshalOptions{
		UseProtoNames: true,
	}
	protoJSON, err := marshaler.Marshal(pb)
	if err != nil {
		return nil, err
	}

	// 将protoJSON解析为interface{}，以便后续序列化
	var protoData interface{}
	if err := json.Unmarshal(protoJSON, &protoData); err != nil {
		return nil, err
	}
	return protoData, nil
}

// WriteResponse used to write an error and JSON data into response.
func (h *Handler) WriteResponse(c *gin.Context, err error, data interface{}) {
	var debug bool
	if h.config != nil && !h.config.Mode.IsProd() {
		debug = true
	}

	WriteToResponse(c, debug, err, data)
}

func WriteToResponse(c *gin.Context, debug bool, err error, data interface{}) {
	if err != nil {
		coder := errorx.ParseCoder(err, debug)

		c.JSON(coder.HTTPStatus(), Response{
			Code:      errorx.ErrorCode(coder.Code()),
			Message:   coder.String(),
			Reference: coder.Reference(),
			Data:      data,
		})
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, Response{
		Code: 0,
		Data: data,
	})
}

func (h *Handler) BindError(c *gin.Context, err error) {
	// bad request need more details for debugging
	err = errorx.WrapC(err, errorx.ErrBind, err.Error(), "")
	h.WriteResponse(c, err, nil)
}

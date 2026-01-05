package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 基础序列化结构
type Response struct {
	Code int         `json:"code"` // 业务码
	Msg  string      `json:"msg"`  // 提示信息
	Data interface{} `json:"data"` // 数据
}

// Result 统一返回方法
// httpCode: HTTP 状态码 (如 200, 400, 500)
// errCode: 业务状态码 (如 0, 10001)
// msg: 提示信息
// data: 返回数据
func Result(c *gin.Context, httpCode int, errCode int, msg string, data interface{}) {
	c.JSON(httpCode, Response{
		Code: errCode,
		Msg:  msg,
		Data: data,
	})
}

// Success 成功返回
func Success(c *gin.Context, data interface{}) {
	Result(c, http.StatusOK, CodeSuccess, GetMsg(CodeSuccess), data)
}

// Fail 失败返回
func Fail(c *gin.Context, errCode int, msg ...string) {
	finalMsg := GetMsg(errCode)

	if len(msg) > 0 {
		finalMsg = msg[0]
	}

	Result(c, http.StatusOK, errCode, finalMsg, nil)
}

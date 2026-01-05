package response

// 业务状态码
const (
	CodeSuccess = 0   // 成功
	CodeFail    = 500 // 错误

	// 业务错误码
	CommonError = 10001 // 普通错误
	ParamError  = 20001 // 参数错误
	AuthError   = 30001 // Token无效
)

// MsgFlags 状态码对于的提示信息
var MsgFlags = map[int]string{
	CodeSuccess: "success",
	CodeFail:    "server error",
	AuthError:   "Token无效或已过期",
	ParamError:  "参数错误",
}

// GetMsg 获取状态码对应的消息
func GetMsg(code int) string {
	if msg, ok := MsgFlags[code]; ok {
		return msg
	}
	return MsgFlags[CodeFail]
}

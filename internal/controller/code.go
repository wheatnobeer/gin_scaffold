package controller

// ResCode 响应状态码类型
type ResCode int

// 响应状态码定义
const (
	CodeSuccess ResCode = 1000 + iota
	CodeInvalidParam
	CodeUserExist
	CodeUserNotExist
	CodeInvalidPassword
	CodeServerBusy
	CodeLoginFail
	CodeInsufficientPermissions

	// Token 相关错误码
	CodeNeedAuthToken ResCode = 9000 + iota
	CodeInvalidFormatAuthToken
	CodeInvalidAuthToken
)

// codeMsgMap 状态码对应的消息
var codeMsgMap = map[ResCode]string{
	CodeSuccess:                 "success",
	CodeInvalidParam:            "参数错误",
	CodeServerBusy:              "服务繁忙",
	CodeLoginFail:               "登录验证信息不符",
	CodeInsufficientPermissions: "权限不足或数据不存在",
	CodeNeedAuthToken:           "请求头中auth为空",
	CodeInvalidFormatAuthToken:  "请求头中authToken格式有误",
	CodeInvalidAuthToken:        "无效的AuthToken",
}

// Msg 获取状态码对应的消息
func (c ResCode) Msg() string {
	msg, ok := codeMsgMap[c]
	if !ok {
		return "未知错误"
	}
	return msg
}

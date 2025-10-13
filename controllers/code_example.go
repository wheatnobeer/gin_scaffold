package controllers

type ResCode int

const (
	CodeSuccess ResCode = 1000 + iota
	CodeInvalidParam
	CodeUserExist
	CodeUserNotExist
	CodeInvalidPassword
	CodeSeverBusy
	CodeLoginFail

	CodeNeedAuthToken
	CodeInvalidFormatAuthToken
	CodeInvalidAuthToken
)

var codeMsgMap = map[ResCode]string{
	CodeSuccess:                "success！",
	CodeInvalidParam:           "请求参数错误",
	CodeUserExist:              "用户名已存在",
	CodeUserNotExist:           "用户名不存在",
	CodeInvalidPassword:        "用户名或密码错误",
	CodeSeverBusy:              "服务繁忙",
	CodeLoginFail:              "登录验证信息不符",
	CodeNeedAuthToken:          "请求头中auth为空",
	CodeInvalidFormatAuthToken: "请求头中authToken格式有误",
	CodeInvalidAuthToken:       "无效的AuthToken",
}

func (c ResCode) Msg() string {
	return codeMsgMap[c]
}

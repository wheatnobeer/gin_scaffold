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

	// Customer 相关错误码
	CodeCustomerExist
	CodeCustomerNotExist

	// SOP 相关错误码
	CodeSOPTemplateExist
	CodeSOPTemplateNotExist

	// Scene 相关错误码
	CodeSceneExist
	CodeSceneNotExist

	// Call_Record 相关错误
	CodeCallRecordNotExist

	// Config 相关错误码
	CodeConfigNotExist

	// NLP 相关错误码
	CodeNlpResultNotExist

	// aggregation_result 相关错误码
	CodeAggregationResultNotExist

	// Token 相关错误码
	CodeNeedAuthToken ResCode = 9000 + iota
	CodeInvalidFormatAuthToken
	CodeInvalidAuthToken
)

// codeMsgMap 状态码对应的消息
var codeMsgMap = map[ResCode]string{
	CodeSuccess:                   "success",
	CodeInvalidParam:              "参数错误",
	CodeServerBusy:                "服务繁忙",
	CodeLoginFail:                 "登录验证信息不符",
	CodeInsufficientPermissions:   "权限不足或数据不存在",
	CodeNeedAuthToken:             "请求头中auth为空",
	CodeInvalidFormatAuthToken:    "请求头中authToken格式有误",
	CodeInvalidAuthToken:          "无效的AuthToken",
	CodeCustomerExist:             "客户已存在",
	CodeCustomerNotExist:          "客户不存在",
	CodeSOPTemplateExist:          "SOP模板已存在",
	CodeSOPTemplateNotExist:       "SOP模板不存在",
	CodeSceneExist:                "场景已存在",
	CodeSceneNotExist:             "场景不存在",
	CodeCallRecordNotExist:        "通话记录不存在或权限不足",
	CodeConfigNotExist:            "配置不存在或权限不足",
	CodeNlpResultNotExist:         "NLP分析结果不存在",
	CodeAggregationResultNotExist: "聚合结果不存在",
}

// Msg 获取状态码对应的消息
func (c ResCode) Msg() string {
	msg, ok := codeMsgMap[c]
	if !ok {
		return "未知错误"
	}
	return msg
}

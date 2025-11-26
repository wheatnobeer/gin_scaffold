package mysql

import "errors"

var (
	// 客户相关错误
	ErrorCustomerNotExist = errors.New("客户不存在")
	ErrorCustomerExist    = errors.New("客户已存在")

	// SOP模板相关错误
	ErrorSOPTemplateNotExist = errors.New("SOP模板不存在")
	ErrorSOPTemplateExist    = errors.New("SOP模板已存在")

	// 场景相关错误
	ErrorSceneNotExist = errors.New("场景不存在")
	ErrorSceneExist    = errors.New("场景已存在")

	// 评分维度相关错误
	ErrorScoringDimensionNotExist = errors.New("评分维度不存在")
	ErrorScoringDimensionExist    = errors.New("评分维度已存在")

	// 通话记录相关错误
	ErrorRecordNotFound      = errors.New("记录不存在或权限不足")
	ErrorRecordAlreadyExists = errors.New("记录已存在")
	ErrorCallRecordExist     = errors.New("该通话记录已经存在")

	// ASR相关错误
	ErrorAsrNotExist = errors.New("没有该通话ID的ASR结果")

	// NLP相关错误
	ErrorNlpResultNotFound = errors.New("NLP结果不存在")
	ErrorNlpResultExist    = errors.New("NLP结果已存在")

	// 聚合报告相关错误
	ErrorAggregationResultNotExist = errors.New("聚合报告不存在")

	// 系统配置相关错误
	ErrorSystemConfigNotExist = errors.New("系统配置不存在")
	ErrorSystemConfigExist    = errors.New("系统配置已存在")

	// 用户相关错误
	ErrorUserExist     = errors.New("用户已经存在")
	ErrorUserNotExist  = errors.New("不存在用户")
	ErrorWrongPassword = errors.New("密码错误")

	// 其他错误
	ErrorInvalidCommunityId = errors.New("没有该ID的community")
	ErrorInvalidTaskId      = errors.New("没有该ID的task")
)

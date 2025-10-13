package mysql

import "errors"

var (
	ErrorUserExist          = errors.New("用户已经存在")
	ErrorUserNotExist       = errors.New("不存在用户")
	ErrorWrongPassword      = errors.New("密码错误")
	ErrorInvalidCommunityId = errors.New("没有该ID的community")
)

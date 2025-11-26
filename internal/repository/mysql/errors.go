package mysql

import "errors"

var (

	// 用户相关错误
	ErrorUserExist     = errors.New("用户已经存在")
	ErrorUserNotExist  = errors.New("不存在用户")
	ErrorWrongPassword = errors.New("密码错误")
)

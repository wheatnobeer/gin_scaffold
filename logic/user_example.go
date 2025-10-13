package logic

import (
	"gin_scaffold/dao/mysql"
	"gin_scaffold/models"
)

const secret = "renzhen"

func SignUp(p *models.ParamSignUp) (err error) {
	//判断存在
	err = mysql.CheckUserExist(p.Username)
	if err != nil {
		return err
	}

	//生成UID
	//userID := snowflake.GenID()
	//构造一个User实例
	u := &models.User{
		//UserID:   userID,
		Username: p.Username,
		//Password: md5Password(p.Password),
	}
	//保存进入数据库
	err = mysql.InsertUser(u)
	return err
}

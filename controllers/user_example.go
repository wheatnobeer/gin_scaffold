package controllers

import (
	"errors"
	"gin_scaffold/dao/mysql"
	"gin_scaffold/logic"
	"gin_scaffold/models"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func SignUpHandler(c *gin.Context) {
	//参数校验
	p := new(models.ParamSignUp)
	err := c.ShouldBindJSON(&p)
	if err != nil {
		//判断err是否为validator.ValidationErrors类型
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			zap.L().Error("Sign up Param Validator", zap.Error(err))
			ResponseErrorWithMsg(c, CodeSeverBusy, err.Error())
			return
		}
		zap.L().Error("Sign up with invalid param", zap.Error(err))
		ResponseErrorWithMsg(c, CodeInvalidParam, removeTopStruct(errs.Translate(trans)))
		return
	}
	//业务处理
	err = logic.SignUp(p)
	if err != nil {
		zap.L().Info("注册失败", zap.Error(err))
		if errors.Is(err, mysql.ErrorUserExist) {
			ResponseError(c, CodeUserExist)
			return
		} else {
			ResponseErrorWithMsg(c, CodeSeverBusy, err.Error())
			return
		}
		return
	}
	//返回响应
	ResponseSuccess(c, nil)
}

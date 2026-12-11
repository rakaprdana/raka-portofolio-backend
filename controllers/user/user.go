package controllers

import (
	"net/http"
	commErr "raka-portofolio-backend/common/errors"
	"raka-portofolio-backend/common/responses"
	"raka-portofolio-backend/domains/dto"
	"raka-portofolio-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UserController struct {
	services services.IServiceRegistry
}

type IUserController interface {
	Login(*gin.Context)
	GetUserLogin(*gin.Context)
}

func NewUserController(services services.IServiceRegistry) IUserController {
	return &UserController{
		services: services,
	}
}

func (u *UserController) Login(c *gin.Context) {
	req := &dto.LoginRequest{}

	err := c.ShouldBindJSON(req)
	if err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  c,
		})
		return
	}

	validate := validator.New()
	err = validate.Struct(req)
	if err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHttpResp{
			Code:    http.StatusUnprocessableEntity,
			Message: &errMessage,
			Data:    errResponse,
			Err:     err,
			Gin:     c,
		})
		return
	}

	user, err := u.services.GetUser().Login(c, req)
	if user.User.Username != req.Username {
		errMessage := http.StatusText(http.StatusNotFound)
		responses.HttpResponse(responses.ParamHttpResp{
			Code:    http.StatusNotFound,
			Err:     err,
			Message: &errMessage,
			Gin:     c,
		})
		return
	}

	responses.HttpResponse(responses.ParamHttpResp{
		Code:  http.StatusOK,
		Data:  user.User,
		Token: &user.Token,
		Gin:   c,
	})
}

func (u *UserController) GetUserLogin(c *gin.Context) {
	user, err := u.services.GetUser().GetUserLogin(c.Request.Context())
	if err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusOK,
			Err:  err,
			Gin:  c,
		})
		return
	}
	responses.HttpResponse(responses.ParamHttpResp{
		Code: http.StatusOK,
		Data: user,
		Gin:  c,
	})
}

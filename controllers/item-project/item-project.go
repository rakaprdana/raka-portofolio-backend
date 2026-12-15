package controllers

import (
	"net/http"
	commErr "raka-portofolio-backend/common/errors"
	"raka-portofolio-backend/common/responses"
	"raka-portofolio-backend/domains/dto"
	"raka-portofolio-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type ItemProjectController struct {
	services services.IServiceRegistry
}

type IItemProjectController interface {
	GetAllWithPagination(*gin.Context)
	GetByUUID(*gin.Context)
	Create(*gin.Context)
	Update(*gin.Context)
	Delete(*gin.Context)
}

func NewItemProjectController(services services.IServiceRegistry) IItemProjectController {
	return &ItemProjectController{
		services: services,
	}
}

func (i *ItemProjectController) GetAllWithPagination(c *gin.Context) {
	var params dto.ItemProjectRequestParam

	if err := c.ShouldBindQuery(&params); err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  c,
		})
		return
	}

	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHttpResp{
			Code:    http.StatusUnprocessableEntity,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     c,
		})
		return
	}

	result, err := i.services.GetItemProject().GetAllWithPagination(c, &params)
	if err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  c,
		})
		return
	}

	responses.HttpResponse(responses.ParamHttpResp{
		Code: http.StatusOK,
		Data: result,
		Gin:  c,
	})

}

func (i *ItemProjectController) GetByUUID(c *gin.Context) {
	result, err := i.services.GetItemProject().GetByUUID(c, c.Param("uuid"))

	if err != nil {
		errMessage := http.StatusText(http.StatusNotFound)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHttpResp{
			Code:    http.StatusNotFound,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     c,
		})
		return
	}

	responses.HttpResponse(responses.ParamHttpResp{
		Code: http.StatusOK,
		Data: result,
		Gin:  c,
	})
}

func (i *ItemProjectController) Create(c *gin.Context) {
	req := dto.ItemProjectRequest{}
	if err := c.ShouldBindWith(req, binding.FormMultipart); err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  c,
		})
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHttpResp{
			Code:    http.StatusUnprocessableEntity,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     c,
		})
		return
	}

	result, err := i.services.GetItemProject().Create(c, &req)
	if err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  c,
		})
		return
	}

	responses.HttpResponse(responses.ParamHttpResp{
		Code: http.StatusOK,
		Data: result,
		Gin:  c,
	})
}

func (i *ItemProjectController) Update(c *gin.Context) {
	req := dto.UpdateItemProject{}
	if err := c.ShouldBindWith(c, binding.FormMultipart); err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  c,
		})
		return
	}

	req.UUID = c.Param("uuid")
	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHttpResp{
			Code:    http.StatusUnprocessableEntity,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     c,
		})
		return
	}

	result, err := i.services.GetItemProject().Update(c, c.Param("uuid"), &req)
	if err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusUnprocessableEntity,
			Err:  err,
			Gin:  c,
		})
		return
	}

	responses.HttpResponse(responses.ParamHttpResp{
		Code: http.StatusOK,
		Data: result,
		Gin:  c,
	})
}

func (i *ItemProjectController) Delete(c *gin.Context) {
	if err := i.services.GetItemProject().Delete(c, c.Param("uuid")); err != nil {
		responses.HttpResponse(responses.ParamHttpResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  c,
		})
		return
	}
	responses.HttpResponse(responses.ParamHttpResp{
		Code: http.StatusOK,
		Gin:  c,
	})
}

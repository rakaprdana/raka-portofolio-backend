package routes

import (
	"raka-portofolio-backend/controllers"
	"raka-portofolio-backend/middlewares"

	"github.com/gin-gonic/gin"
)

type UserRoute struct {
	controllers controllers.IControllerRegistry
	group       *gin.RouterGroup
}

type IUserRoute interface {
	Run()
}

func NewUserRoute(
	controllers controllers.IControllerRegistry,
	group *gin.RouterGroup,
) IUserRoute {
	return &UserRoute{
		controllers: controllers,
		group:       group,
	}
}

func (u *UserRoute) Run() {
	group := u.group.Group("/auth")
	group.GET("/user", middlewares.Authenticated(), u.controllers.GetUserController().GetUserLogin)
	group.POST("/login", u.controllers.GetUserController().Login)
}

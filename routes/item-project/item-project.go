package routes

import (
	"raka-portofolio-backend/controllers"
	"raka-portofolio-backend/middlewares"

	"github.com/gin-gonic/gin"
)

type ItemProjectRoute struct {
	controllers controllers.IControllerRegistry
	group       *gin.RouterGroup
}

type IItemProjectRoute interface {
	Run()
}

func NewItemProjectRoute(controllers controllers.IControllerRegistry, group *gin.RouterGroup) IItemProjectRoute {
	return &ItemProjectRoute{
		controllers: controllers,
		group:       group,
	}
}

func (i *ItemProjectRoute) Run() {
	group := i.group.Group("/item-project")

	group.GET("/pagination", middlewares.Authenticated(), i.controllers.GetItemProjectController().GetAllWithPagination)
	group.GET("/:uuid", middlewares.Authenticated(), i.controllers.GetItemProjectController().GetByUUID)
	group.POST("", middlewares.Authenticated(), i.controllers.GetItemProjectController().Create)
	group.PUT("/:uuid", middlewares.Authenticated(), i.controllers.GetItemProjectController().Update)
	group.DELETE("/:uuid", middlewares.Authenticated(), i.controllers.GetItemProjectController().Delete)
}

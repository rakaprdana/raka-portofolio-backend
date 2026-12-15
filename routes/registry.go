package routes

import (
	"raka-portofolio-backend/controllers"
	itemProject "raka-portofolio-backend/routes/item-project"
	user "raka-portofolio-backend/routes/user"

	"github.com/gin-gonic/gin"
)

type Registry struct {
	controllers controllers.IControllerRegistry
	group       *gin.RouterGroup
}

type IRouteRegistry interface {
	Serve()
}

func NewRouteRegistry(
	controllers controllers.IControllerRegistry,
	group *gin.RouterGroup,
) IRouteRegistry {
	return &Registry{
		controllers: controllers,
		group:       group,
	}
}

func (r *Registry) userRoute() user.IUserRoute {
	return user.NewUserRoute(r.controllers, r.group)
}

func (r *Registry) itemProjectRoute() itemProject.IItemProjectRoute {
	return itemProject.NewItemProjectRoute(r.controllers, r.group)
}

func (r *Registry) Serve() {
	r.userRoute().Run()
	r.itemProjectRoute().Run()
}

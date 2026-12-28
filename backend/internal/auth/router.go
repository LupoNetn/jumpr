package auth

import "github.com/gin-gonic/gin"

type router struct {
	rg *gin.RouterGroup
	h  *handler
}

func NewRouter(r *gin.RouterGroup, h *handler) *router {
	return &router{
		rg: r,
		h:  h,
	}
}

func (r *router) SetupRoutes() {
	authGroup := r.rg.Group("/auth")
	{
		authGroup.POST("/login", r.h.loginHandler)
	}
}

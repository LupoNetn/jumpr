package deploy

import (
	"github.com/gin-gonic/gin"
	"github.com/luponetn/jumpr/internal/auth"
)

type router struct {
	rg      *gin.RouterGroup
	h       *handler
	authSvc auth.Service
}

func NewRouter(r *gin.RouterGroup, h *handler, authSvc auth.Service) *router {
	return &router{
		rg:      r,
		h:       h,
		authSvc: authSvc,
	}
}

func (r *router) SetupRoutes() {
	r.rg.POST("/apps/:id/deployments", auth.RequireAuth(r.authSvc), r.h.createDeploymentHandler)
}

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
	authRequired := auth.RequireAuth(r.authSvc)
	r.rg.POST("/apps/:id/deployments", authRequired, r.h.createDeploymentHandler)
	r.rg.GET("/apps/:id/deployments", authRequired, r.h.listDeploymentsHandler)
	r.rg.GET("/apps/:id/deployments/:deploymentId", authRequired, r.h.getDeploymentHandler)
	r.rg.GET("/apps/:id/deployments/:deploymentId/logs", authRequired, r.h.listDeploymentLogsHandler)
}

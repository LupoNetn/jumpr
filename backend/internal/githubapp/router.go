package githubapp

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

	ghGroup := r.rg.Group("/github")
	{
		ghGroup.GET("/install", auth.RequireAuth(r.authSvc), r.h.installationHandler)
		ghGroup.GET("/install/callback", auth.RequireAuth(r.authSvc), r.h.callbackHandler)
		ghGroup.GET("/installations", auth.RequireAuth(r.authSvc), r.h.listInstallationsHandler)
		ghGroup.GET("/repos", auth.RequireAuth(r.authSvc), r.h.listRepositoriesHandler)
	}
}

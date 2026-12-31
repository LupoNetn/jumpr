package apps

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
	return &router{rg: r, h: h, authSvc: authSvc}
}

func (r *router) SetupRoutes() {
	group := r.rg.Group("/apps", auth.RequireAuth(r.authSvc))
	group.POST("", r.h.createAppHandler)
	group.GET("", r.h.listAppsHandler)
	group.GET("/:id", r.h.getAppHandler)
	group.PATCH("/:id", r.h.updateAppSettingsHandler)
}

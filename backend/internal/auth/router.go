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
		authGroup.GET("/github", r.h.loginHandler)
		authGroup.GET("/github/callback", r.h.callbackHandler)
		authGroup.POST("/refresh", r.h.refreshHandler)
		authGroup.POST("/logout", r.h.logoutHandler)
		authGroup.GET("/me", RequireAuth(r.h.service), r.h.meHandler)
	}
}

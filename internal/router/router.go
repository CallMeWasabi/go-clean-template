package router

import (
	"github.com/CallMeWasabi/go-clean-template/internal/handlers"
	"github.com/gin-gonic/gin"
)

type Router struct {
	g        *gin.Engine
	handlers *handlers.Handlers
}

func NewRouter(
	g *gin.Engine,
	h *handlers.Handlers,
) Router {
	return Router{
		g:        g,
		handlers: h,
	}
}

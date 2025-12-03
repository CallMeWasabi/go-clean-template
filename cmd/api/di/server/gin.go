package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CallMeWasabi/go-clean-template/internal/config"
	"github.com/CallMeWasabi/go-clean-template/internal/handlers"
	"github.com/CallMeWasabi/go-clean-template/internal/router"
	"github.com/CallMeWasabi/go-clean-template/internal/utils/servererr"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type GinServer struct {
	config   *config.Config
	handlers *handlers.Handlers
	database *mongo.Database
}

func NewGinServer(
	config *config.Config,
	handlers *handlers.Handlers,
	database *mongo.Database,
) *GinServer {
	return &GinServer{
		config:   config,
		handlers: handlers,
		database: database,
	}
}

func (s *GinServer) Start() {
	g := gin.Default()

	allowOrigins := []string{fmt.Sprintf("http://localhost:%s", s.config.Port), "https://witx.in.th"}
	g.Use(cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           24 * time.Hour,
	}))
	g.Use(servererr.GinHTTPErrorHandler())

	r := router.NewRouter(g, s.handlers)
	r.RegisterAPIRoutes()

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", s.config.Port),
		Handler: g,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.WithError(err).Error("Server Shutdown")
	}

	log.Info("Server exiting")
}

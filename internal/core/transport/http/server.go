package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "github.com/vkutonov/BugTracker/docs"
	"github.com/vkutonov/BugTracker/web"
)

type HTTPServer struct {
	engine     *gin.Engine
	httpServer *http.Server
	public     *gin.RouterGroup
	protected  *gin.RouterGroup
}

func NewHTTPServer(cfg Config, middlewares ...gin.HandlerFunc) *HTTPServer {
	gin.SetMode(cfg.Mode)
	r := gin.New()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Use(
		gin.Logger(),
		gin.Recovery(),
	)

	files := gin.WrapH(http.FileServer(http.FS(web.Files)))
	static := func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		files(c)
	}

	for _, path := range []string{
		"/", "/index.html", "/dashboard.html", "/kanban.html",
		"/requests.html", "/settings.html", "/ticket-form.html", "/ticket.html",
		"/css/*filepath", "/js/*filepath",
	} {
		r.Match([]string{http.MethodGet, http.MethodHead}, path, static)
	}

	api := r.Group("/api/v1")
	public := api.Group("")
	protected := api.Group("")

	protected.Use(middlewares...)

	return &HTTPServer{
		engine:    r,
		public:    public,
		protected: protected,
		httpServer: &http.Server{
			Addr:         cfg.Addr,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			Handler:      r,
		},
	}

}

func (s *HTTPServer) Start(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		errCh <- s.httpServer.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			err = fmt.Errorf("failed to server start:%w", err)
			return err
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
			return errors.Join(
				fmt.Errorf("shutdown HTTP server: %w", err),
				s.httpServer.Close(),
			)
		}

		return nil
	}

}

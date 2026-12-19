package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vkutonov/BugTracker/internal/core/auth"
	"github.com/vkutonov/BugTracker/internal/core/logger"
	"github.com/vkutonov/BugTracker/internal/core/repository"
	transport_http "github.com/vkutonov/BugTracker/internal/core/transport/http"
	"github.com/vkutonov/BugTracker/internal/core/transport/http/middleware"

	auth_repo "github.com/vkutonov/BugTracker/internal/features/user/repository"
	auth_srv "github.com/vkutonov/BugTracker/internal/features/user/service"
	auth_transport "github.com/vkutonov/BugTracker/internal/features/user/transport"

	project_repo "github.com/vkutonov/BugTracker/internal/features/project/repository"
	project_srv "github.com/vkutonov/BugTracker/internal/features/project/service"
	project_transport "github.com/vkutonov/BugTracker/internal/features/project/transport"

	join_request_repo "github.com/vkutonov/BugTracker/internal/features/member_ship/repository/join_request"
	membership_repo "github.com/vkutonov/BugTracker/internal/features/member_ship/repository/member_ship"
	membership_srv "github.com/vkutonov/BugTracker/internal/features/member_ship/service"
	membership_transport "github.com/vkutonov/BugTracker/internal/features/member_ship/transport"
	ticket_repo "github.com/vkutonov/BugTracker/internal/features/ticket/repository"
	ticket_srv "github.com/vkutonov/BugTracker/internal/features/ticket/service"
	ticket_transport "github.com/vkutonov/BugTracker/internal/features/ticket/transport"
)

var Timezone = time.UTC

// @title BugTracker API
// @version 1.0
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите Bearer <токен>
func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGTERM,
		syscall.SIGINT,
	)
	defer cancel()

	cfg := logger.NewConfigMust()

	log, err := logger.NewLogger(cfg)
	if err != nil {
		panic(fmt.Errorf("failed to init logger:%w", err))
	}

	defer func() {
		if err := log.Close(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()

	log.Info("Init Logger")

	pool, err := repository.NewPool(ctx, repository.NewMustConfig())
	if err != nil {
		panic(fmt.Errorf("failed to init pool: %w", err))
	}
	defer pool.Close()
	log.Info("Init pgx pool")

	jwtManager := auth.NewManager(auth.NewConfigMust())
	log.Info("Init JWT Manager")

	server := transport_http.NewHTTPServer(
		transport_http.NewConfigMust(),
		log.Named("http"),
		middleware.JwtAuthMiddleware(jwtManager),
	)
	log.Info("init HTTP server")

	userRepo := auth_repo.NewUserReposiory(pool)
	userService := auth_srv.NewUserService(userRepo, jwtManager)
	authHandler := auth_transport.NewAuthHTTPHandler(userService)

	projectRepo := project_repo.NewProjectRepository(pool)
	projectService := project_srv.NewProjectService(projectRepo)
	projectHandler := project_transport.NewProjectHttpHandler(projectService)

	joinRequestRepo := join_request_repo.NewJoinRequestRepository(pool)
	membershipRepo := membership_repo.NewMembershipRepository(pool)
	membershipService := membership_srv.NewJoinRequestService(joinRequestRepo, membershipRepo)
	membershipHandler := membership_transport.NewMembershipHttpHandler(membershipService)

	ticketRepo := ticket_repo.NewTicketRepository(pool)
	ticketSrv := ticket_srv.NewTicketService(ticketRepo, projectService)
	ticketHandler := ticket_transport.NewTicketHTTPHandler(ticketSrv)

	server.RegisterRoutes(transport_http.NewHandlers(authHandler, projectHandler, membershipHandler, ticketHandler))

	log.Info("HTTP server starting...")
	if err := server.Start(ctx); err != nil {
		panic(err)
	}

}

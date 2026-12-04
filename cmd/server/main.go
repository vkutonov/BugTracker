package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/vkutonov/BugTracker/internal/core/auth"
	"github.com/vkutonov/BugTracker/internal/core/repository"
	transport_http "github.com/vkutonov/BugTracker/internal/core/transport/http"
	"github.com/vkutonov/BugTracker/internal/core/transport/http/middleware"
	auth_repo "github.com/vkutonov/BugTracker/internal/features/auth/repository"
	auth_srv "github.com/vkutonov/BugTracker/internal/features/auth/service"
	auth_transport "github.com/vkutonov/BugTracker/internal/features/auth/transport"

	project_repo "github.com/vkutonov/BugTracker/internal/features/project/repository"
	project_srv "github.com/vkutonov/BugTracker/internal/features/project/service"
	project_transport "github.com/vkutonov/BugTracker/internal/features/project/transport"

	join_request_repo "github.com/vkutonov/BugTracker/internal/features/member_ship/repository/join_request"
	membership_repo "github.com/vkutonov/BugTracker/internal/features/member_ship/repository/member_ship"
	membership_srv "github.com/vkutonov/BugTracker/internal/features/member_ship/service"
	membership_transport "github.com/vkutonov/BugTracker/internal/features/member_ship/transport"
)

var Timezone = time.UTC

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGTERM,
		syscall.SIGINT,
	)
	defer cancel()

	pool, err := repository.NewPool(ctx, repository.NewMustConfig())
	if err != nil {
		panic(fmt.Errorf("failed to init pool: %w", err))
	}
	defer pool.Close()
	log.Println("Init pgx pool")

	jwtManager := auth.NewManager(auth.NewConfigMust())
	log.Println("Init JWT Manager")

	server := transport_http.NewHTTPServer(
		transport_http.NewConfigMust(),
		middleware.JwtAuthMiddleware(jwtManager),
	)
	log.Println("init HTTP server")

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

	server.RegisterRoutes(transport_http.NewHandlers(authHandler, projectHandler, membershipHandler))

	log.Println("HTTP server starting...")
	if err := server.Start(ctx); err != nil {
		panic(err)
	}

}

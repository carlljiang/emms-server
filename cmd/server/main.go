package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/emms-org/emms-server/internal/config"
	"github.com/emms-org/emms-server/internal/database"
	"github.com/emms-org/emms-server/internal/handler"
	"github.com/emms-org/emms-server/internal/model"
	"github.com/emms-org/emms-server/internal/repository"
	"github.com/emms-org/emms-server/internal/router"
	"github.com/emms-org/emms-server/internal/service"
	jwtpkg "github.com/emms-org/emms-server/pkg/jwt"
)

func main() {
	// load config — try local config first, fall back to default
	cfgPath := ""
	if _, err := os.Stat("configs/config.local.yaml"); err == nil {
		cfgPath = "configs/config.local.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// init database
	db, err := database.InitMySQL(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to init MySQL: %v", err)
	}
	defer database.Close()

	// auto migrate
	if err := database.AutoMigrate(db,
		&model.User{},
		&model.Address{},
		&model.Category{},
		&model.Brand{},
		&model.SPU{},
		&model.SKU{},
		&model.Order{},
		&model.OrderItem{},
		&model.CartItem{},
	); err != nil {
		log.Fatalf("Failed to migrate: %v", err)
	}

	// init Redis (optional, graceful skip if unavailable)
	_, err = database.InitRedis(&cfg.Redis)
	if err != nil {
		log.Printf("[WARN] Redis not available, running without cache: %v", err)
	} else {
		defer database.RedisClose()
	}

	// init JWT
	jwtManager := jwtpkg.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpireTime)

	// init repositories
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// init services
	userSvc := service.NewUserService(userRepo, jwtManager)
	productSvc := service.NewProductService(productRepo)
	orderSvc := service.NewOrderService(orderRepo, productRepo)

	// init handlers
	userHandler := handler.NewUserHandler(userSvc)
	productHandler := handler.NewProductHandler(productSvc)
	orderHandler := handler.NewOrderHandler(orderSvc)

	// setup router
	r := router.SetupRouter(jwtManager, userHandler, productHandler, orderHandler)

	// start server
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}

	go func() {
		log.Printf("[Server] Starting EMMS server on port %s (mode: %s)", cfg.Server.Port, cfg.Server.Mode)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[Server] Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced shutdown: %v", err)
	}

	log.Println("[Server] Server exited gracefully")
}

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kuohu233/alert-system/internal/auth"
	"github.com/kuohu233/alert-system/internal/evaluator"
	"github.com/kuohu233/alert-system/internal/middleware"

	"github.com/kuohu233/alert-system/internal/handler"
	"github.com/kuohu233/alert-system/internal/repository"
	"github.com/kuohu233/alert-system/internal/service"
	"github.com/kuohu233/alert-system/pkg/config"
	"github.com/kuohu233/alert-system/pkg/database"
	"github.com/kuohu233/alert-system/pkg/redis"

	"github.com/kuohu233/alert-system/internal/model"
	"github.com/kuohu233/alert-system/pkg/kafka"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgresDB(
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer db.Close()

	redisClient, err := redis.NewClient(cfg.RedisAddr)
	if err != nil {
		log.Fatalf("failed to connect redis: %v", err)
	}
	defer redisClient.Close()

	producer := kafka.NewAlertProducer(cfg.KafkaBroker, "alerts")
	defer producer.Close()

	consumer := kafka.NewAlertConsumer(cfg.KafkaBroker, "alerts", "alert-processor")
	defer consumer.Close()

	// service side
	repo := repository.NewAlertRepository(db)
	svc := service.NewAlertService(repo)
	h := handler.NewAlertHandler(svc, producer)

	// 后台 consumer
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go consumer.Start(ctx, func(ctx context.Context, event *model.AlertEvent) error {
		if event.Status == "resolved" {
			resolvedAt := time.Now()
			if event.ResolvedAt != nil {
				resolvedAt = *event.ResolvedAt
			}
			return repo.ResolveEvent(event.RuleID, resolvedAt)
		}
		log.Printf("received alert event: %s cluster=%s value=%.2f", event.ID, event.ClusterID, event.MetricValue)
		return repo.CreateEvent(event)
	})

	// 接入 evaluator
	dedup := redis.NewDeduplicator(redisClient)
	eval := evaluator.New(svc, evaluator.NewSimulator(), dedup, producer,
		5*time.Second, time.Minute) // 测试用：5 秒评估一次，去重窗口 1 分钟
	go eval.Run(ctx)

	// http service
	//r := gin.Default()
	//r.Use(middleware.RateLimit(redisClient, 5, time.Minute)) // 先设成 5，方便测试
	//h.RegisterRoutes(r)

	tm := auth.NewTokenManager(cfg.JWTSecret, 24*time.Hour)
	authHandler := handler.NewAuthHandler(tm, cfg.AdminUser, cfg.AdminPassword)

	r := gin.Default()
	r.Use(middleware.RateLimit(redisClient, 100, time.Minute))

	r.POST("/api/v1/auth/login", authHandler.Login)
	h.RegisterRoutes(r, middleware.Auth(tm))

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	go func() {
		log.Printf("server starting on :%s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
}

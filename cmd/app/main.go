package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"subscription-service/internal/config"
	"subscription-service/internal/repository"
	"subscription-service/internal/service"
	httpTransport "subscription-service/internal/transport/http"
	"subscription-service/internal/utils"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"syscall"
	"time"
)

// @title Subscription Aggregator API
// @version 1.0
// @description REST API для управления подписками пользователей
// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("ошибка загрузки конфига: %v\n", err)
		os.Exit(1)
	}

	// Инициализация логгера
	logger, err := utils.NewLogger(cfg.Env)
	if err != nil {
		fmt.Printf("ошибка инициализации логгера: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("запуск сервиса...",
		zap.String("env", cfg.Env),
		zap.Int("port", cfg.Port),
	)

	// Инициализация БД
	db, err := utils.InitDB(cfg, logger)
	if err != nil {
		logger.Fatal("не удалось подключиться к БД", zap.Error(err))
	}
	defer db.Close()

	// Инициализация слоёв
	repo := repository.NewPostgresRepo(db, logger)
	svc := service.NewService(repo)
	handler := httpTransport.NewHandler(svc, logger)
	router := httpTransport.NewRouter(handler, logger)

	// Запуск сервера
	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Группа для ожидания завершения горутин
	g, ctx := errgroup.WithContext(context.Background())

	// Горутина запуска сервера
	g.Go(func() error {
		logger.Info("сервер запущен", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("ошибка запуска сервера", zap.Error(err))
			return err
		}
		return nil
	})

	// Горутина ожидания сигнала завершения
	g.Go(func() error {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		select {
		case <-quit:
			logger.Info("получен сигнал завершения...")
			break
		case <-ctx.Done():
			break
		}

		// Плавное завершение
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("ошибка завершения сервера", zap.Error(err))
			return err
		}

		logger.Info("сервер остановлен")
		return nil
	})

	// Ждём завершения
	if err := g.Wait(); err != nil {
		logger.Error("ошибка в работе приложения", zap.Error(err))
		os.Exit(1)
	}
}

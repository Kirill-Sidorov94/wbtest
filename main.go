package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"wbtest/internal/config"
	"wbtest/internal/database"
	"wbtest/internal/database/postgres"
	"wbtest/internal/handler"
	"wbtest/internal/kafka"
	"wbtest/internal/redis"
	"wbtest/internal/repository/orderrepo"
	"wbtest/internal/router"
	"wbtest/internal/server"
	"wbtest/internal/services/getorder"
	"wbtest/internal/services/insertorders"
	"wbtest/internal/services/restorecache"
)

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	config, err := config.New()
	if err != nil {
		return fmt.Errorf("main.Run(): %w", err)
	}

	if err := database.RunMigrations(config.DB.DSN); err != nil {
		return fmt.Errorf("main.Run(): %w", err)
	}

	db, err := postgres.New(&postgres.Options{
		DSN: config.DB.DSN,
	})
	if err != nil {
		return fmt.Errorf("main.Run(): %w", err)
	}
	defer db.Close()

	redis, err := redis.New(&redis.Options{
		Addr:     config.Redis.Addr,
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
	})
	if err != nil {
		return fmt.Errorf("main.Run(): %w", err)
	}
	defer redis.Close()
	
	kafka, err := kafka.New(&kafka.Options{
		BrokersUri: config.Kafka.BrokersUri,
	})
	if err != nil {
		return fmt.Errorf("main.Run(): %w", err)
	}

	orderRepo := orderrepo.New(&orderrepo.Options{DB: db})
	restoreCacheService := restorecache.New(&restorecache.Options{
		OrderRepo: orderRepo,
		Redis:     redis,
	})
	insertOrdersService := insertorders.New(&insertorders.Options{
		OrderRepo: orderRepo,
		Kafka:     kafka,
		Redis:     redis,
	})
	getOrderService := getorder.New(&getorder.Options{
		OrderRepo: orderRepo,
		Redis:     redis,
	})
	handler := handler.New(&handler.Options{GetOrderService: getOrderService})
	router := router.New(&router.Options{Handler: handler})
	server := server.New(&server.Options{Router: router, Port: config.Server.Port})

	ctx, cancel := context.WithCancel(context.Background())
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	// Запускаем сервисы
	go func() {
		restoreCacheService.Call(ctx)
	}()

	go func() {
		insertOrdersService.SendFakeDataProcess(ctx)
	}()

	go func() {
		insertOrdersService.Call(ctx)
	}()

	//Запуск сервера
	errorChan := make(chan error, 1)
	go func() {
		if err := server.Run(ctx); err != nil {
			errorChan <- err
		}
	}()

	// Процесс шатдауна
	select {
	case sig := <-quit:
		log.Printf("main.Run(): received signal: %v", sig)
		cancel()
	case err := <-errorChan:
		log.Printf("main.Run(): server crashed: %v", err)
		cancel()
	case <-ctx.Done():
		log.Printf("main.Run(): context canceled externally")
	}

	close(quit)
	close(errorChan)
	
	log.Print("main.Run(): application shutdown completed")
	return nil
}

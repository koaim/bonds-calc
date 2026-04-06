package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/makarychev13/bonds-calc/internal/handler/bonds"
	"github.com/makarychev13/bonds-calc/internal/provider/tbank"
	bondsuc "github.com/makarychev13/bonds-calc/internal/usecase/bonds"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"opensource.tbank.ru/invest/invest-go/investgo"
)

func main() {
	config, err := investgo.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("config loading error %v", err.Error())
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)
	defer cancel()
	// сдк использует для внутреннего логирования investgo.Logger
	// для примера передадим uber.zap
	zapConfig := zap.NewDevelopmentConfig()
	zapConfig.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.DateTime)
	zapConfig.EncoderConfig.TimeKey = "time"
	l, err := zapConfig.Build()
	logger := l.Sugar()
	if err != nil {
		log.Fatalf("logger creating error %v", err)
	}
	// создаем клиента для investAPI, он позволяет создавать нужные сервисы и уже
	// через них вызывать нужные методы
	client, err := investgo.NewClient(ctx, config, logger)
	if err != nil {
		logger.Fatalf("client creating error %v", err.Error())
	}
	defer func() {
		logger.Infof("closing client connection")
		err := client.Stop()
		if err != nil {
			logger.Errorf("client shutdown error %v", err.Error())
		}
	}()

	bondsApi, err := tbank.NewClient(context.Background(), config, logger)
	if err != nil {
		logger.Error(err)
		return
	}

	_, err = bondsApi.GetBond(context.Background(), "042e1499-0594-4478-b4b4-2eddcdabb602")
	fmt.Println(err)

	mux := http.NewServeMux()
	mux.Handle("POST /find", bonds.NewSearchHandler(bondsApi))
	mux.Handle("POST /calcProfit", bonds.NewProfitHandler(bondsuc.NewProfitCalculator(bondsApi)))

	server := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		Handler:      mux,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", "err", err)
	}
}

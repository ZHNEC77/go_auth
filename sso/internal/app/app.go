package app

import (
	grpcapp "go_dev/internal/app/grpc"
	"log/slog"
	"time"
)

type App struct {
	GRPCrv *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	storagePath string,
	tokenTTL time.Duration,
) *App {
	grpcApp := grpcapp.New(log, grpcPort)
	return &App{
		GRPCrv: grpcApp,
	}
}

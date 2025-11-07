package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/khIbrahim/go-print-service/internal/config"
	"github.com/khIbrahim/go-print-service/internal/logger"
	"github.com/khIbrahim/go-print-service/internal/printer"
	"github.com/khIbrahim/go-print-service/internal/queue"
	"github.com/khIbrahim/go-print-service/internal/server"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Erreur fatale: %v", err)
	}
}

func run() error {
	if err := config.LoadConfig(); err != nil {
		return fmt.Errorf("erreur lors de l'initialisation de la config : %v", err)
	}

	logger.Init()

	slog.Info("démarrage du service")

	printService := printer.NewPrintService(config.Cfg)
	log.Printf("Print service chargés avec %d imprimantes", len(printService.ListPrinters()))

	store, err := queue.NewJobStore(config.Cfg)
	if err != nil {
		return fmt.Errorf("erreur lors de la connexion à la base de données : %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	jobQueue := queue.NewQueue(store, printService, 5)
	go jobQueue.Start(ctx)

	srv, err := server.New(config.Cfg, jobQueue)
	if err != nil {
		return fmt.Errorf("erreur lors de l'initialisation du serveur : %v", err)
	}

	go func() {
		log.Printf("Serveur démarré sur %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil {
			log.Printf("Serveur arrêté: %v", err)
		}
	}()

	signChan := make(chan os.Signal, 1)
	signal.Notify(signChan, syscall.SIGINT, syscall.SIGTERM)

	sign := <-signChan
	log.Printf("Signal reçu: %v. Arrêt en cours...", sign)

	cancel()
	jobQueue.Wait()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("erreur lors de l'arrêt du serveur : %v", err)
	}

	log.Println("Application arrêtée proprement")
	return nil
}

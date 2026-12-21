package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	nethttp "github.com/suggejimood/go-learning-journey/16-net-http"
)

func main() {
	addr := flag.String("addr", ":8080", "dinlenecek adres")
	flag.Parse()

	logger := log.New(os.Stdout, "[http] ", log.LstdFlags)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := nethttp.NewServer(*addr, nethttp.NewHandler(nethttp.NewMemoryStore(), logger))

	logger.Printf("sunucu %s adresinde çalışıyor (durdurmak için Ctrl+C)", *addr)
	if err := nethttp.Run(ctx, srv, 5*time.Second); err != nil {
		logger.Fatal(err)
	}
	logger.Println("sunucu düzgünce kapandı")
}

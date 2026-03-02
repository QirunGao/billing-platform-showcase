package main

import (
	"log"
	"net/http"

	"github.com/gaoqirun/billing-platform-showcase/internal/api"
	"github.com/gaoqirun/billing-platform-showcase/internal/app"
	"github.com/gaoqirun/billing-platform-showcase/internal/mock"
)

func main() {
	quoteRepo := &mock.QuoteRepository{}
	quoteSvc := app.NewQuoteService(quoteRepo)

	h := api.NewRouter(quoteSvc)

	addr := ":8081"
	log.Printf("showcase server listening on %s", addr)
	if err := http.ListenAndServe(addr, h); err != nil {
		log.Fatal(err)
	}
}

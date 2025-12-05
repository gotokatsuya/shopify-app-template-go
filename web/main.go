package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/handler"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/httpserver"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/session"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/shopify"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/auth"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/billing"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/products"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/webhook"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Shopify client (REST/GraphQL).
	shopifyClient := shopify.NewClient(cfg)

	// Session store starts as in-memory; swap with Redis/DB later.
	sessionStore := session.NewMemoryStore()

	// Use case services.
	authService := auth.NewService(cfg, shopifyClient, sessionStore)
	billingService := billing.NewService(cfg, shopifyClient)
	productService := products.NewService(shopifyClient)
	webhookDispatcher := webhook.NewDispatcher(sessionStore)

	// HTTP router and middleware wiring.
	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:            cfg,
		AuthService:       authService,
		BillingService:    billingService,
		ProductService:    productService,
		WebhookDispatcher: webhookDispatcher,
		SessionStore:      sessionStore,
	})

	wrappedHandler := handler.WithMiddleware(
		httpserver.WithAccessControlHeaders(router),
	)

	server := &http.Server{
		Addr:         net.JoinHostPort("", cfg.Port),
		Handler:      wrappedHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	// Graceful shutdown on SIGINT/SIGTERM.
	go func() {
		log.Printf("starting server on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
}

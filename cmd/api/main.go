package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"gta5-rp-exchange/internal/config"
	"gta5-rp-exchange/internal/handlers"
	"gta5-rp-exchange/internal/middleware"
	"gta5-rp-exchange/internal/repository"
	"gta5-rp-exchange/internal/service"
	"gta5-rp-exchange/pkg/auth"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to database")

	userRepo := repository.NewUserRepository(db)
	offerRepo := repository.NewOfferRepository(db)
	dealRepo := repository.NewDealRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)

	jwtService := auth.NewJWTService(cfg.JWT.Secret, cfg.JWT.ExpirationHours)

	userService := service.NewUserService(userRepo, jwtService)
	dealService := service.NewDealService(dealRepo, offerRepo)
	paymentService := service.NewPaymentService(paymentRepo, dealRepo)

	userHandler := handlers.NewUserHandler(userService)
	offerHandler := handlers.NewOfferHandler(offerRepo)
	dealHandler := handlers.NewDealHandler(dealService)
	paymentHandler := handlers.NewPaymentHandler(paymentService)

	authMiddleware := middleware.AuthMiddleware(jwtService)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status": "ok", "message": "GTA5 RP Exchange API is running"}`)
	})

	mux.HandleFunc("/api/register", userHandler.Register)
	mux.HandleFunc("/api/login", userHandler.Login)
	mux.HandleFunc("/api/payments/webhook", paymentHandler.Webhook)

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/api/offers", offerHandler.Create)
	protectedMux.HandleFunc("/api/offers/active", offerHandler.GetActive)
	protectedMux.HandleFunc("/api/deals", dealHandler.Create)
	protectedMux.HandleFunc("/api/deals/status", dealHandler.UpdateStatus)
	protectedMux.HandleFunc("/api/deals/my", dealHandler.GetUserDeals)
	protectedMux.HandleFunc("/api/payments", paymentHandler.Create)

	mux.Handle("/api/offers", authMiddleware(protectedMux))
	mux.Handle("/api/offers/", authMiddleware(protectedMux))
	mux.Handle("/api/deals", authMiddleware(protectedMux))
	mux.Handle("/api/deals/", authMiddleware(protectedMux))
	mux.Handle("/api/payments", authMiddleware(protectedMux))

	addr := ":" + cfg.ServerPort
	log.Printf("Server starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

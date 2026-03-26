package main

import (
	"game-library/internal/config"
	"game-library/internal/db"
	"game-library/internal/env"
	"game-library/internal/handler"
	appmw "game-library/internal/middleware"
	"game-library/internal/route"
	"game-library/internal/store"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
	cfg := config.Config{
		Port: env.GetStr("PORT", ":3000"),
		Db: config.DBConfig{
			Addr:     env.GetStr("DB_ADDR", ""),
			Username: env.GetStr("DB_USER", ""),
			DbName:   env.GetStr("DB_NAME", ""),
		},
		JwtSecret: env.GetStr("JWT_SECRET", ""),
	}
	config.App = cfg

	db, err := db.NewDB(cfg.Db)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	log.Printf("Connected to database with username %s and database %s", cfg.Db.Username, cfg.Db.DbName)
	defer db.Close()

	store := store.NewStorage(db)
	handler := handler.NewHandler(store)
	auth := appmw.AuthToken(store)
	router := route.NewRouter(handler, auth)
	app := &application{
		config:  cfg,
		store:   store,
		handler: handler,
	}

	mux := app.mount(router)
	log.Printf("Server is running on port %s", cfg.Port)
	log.Fatal(app.run(mux))
}

package main

import (
	"log"
	"net/http"
	"os"

	"github.com/JoaoVitorFerreiro/map-maker/internal/database"
	"github.com/JoaoVitorFerreiro/map-maker/internal/handlers"
	"github.com/JoaoVitorFerreiro/map-maker/internal/repository"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
    if err := godotenv.Load(); err != nil {
        log.Println("Arquivo .env não encontrado, usando variáveis padrão")
    }
    
    db, err := database.InitDB()
    if err != nil {
        log.Fatal("Erro ao inicializar banco:", err)
    }
    defer db.Close()
    
    log.Println("Banco de dados conectado com sucesso")
    
    log.Println("Executando migrations...")
    if err := database.RunMigrations(db, "./migrations/001_create_tables.sql"); err != nil {
        log.Fatal("Erro ao executar migrations:", err)
    }
    log.Println("Migrations executadas com sucesso")
    
    locationRepo := repository.NewLocationRepository(db)
    locationHandler := handlers.NewLocationHandler(locationRepo)

    categoryRepo := repository.NewCategoryRepository(db)
    categoryHandler := handlers.NewCategoryHandler(categoryRepo)

    resetHandler := handlers.NewResetHandler(db)
    
    r := mux.NewRouter()
    
    r.Use(func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("Access-Control-Allow-Origin", "*")
            w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
            w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
            
            if r.Method == "OPTIONS" {
                w.WriteHeader(http.StatusOK)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    })
    
    r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status":"ok","message":"Server is running"}`))
    }).Methods("GET")
    
    api := r.PathPrefix("/api/v1").Subrouter()

    api.HandleFunc("/categories", categoryHandler.GetCategories).Methods("GET")
    api.HandleFunc("/categories", categoryHandler.CreateCategory).Methods("POST")
    api.HandleFunc("/categories/{id}", categoryHandler.GetCategory).Methods("GET")
    api.HandleFunc("/categories/{id}", categoryHandler.UpdateCategory).Methods("PUT")
    api.HandleFunc("/categories/{id}", categoryHandler.DeleteCategory).Methods("DELETE")

    api.HandleFunc("/locations", locationHandler.GetLocations).Methods("GET")
    api.HandleFunc("/locations", locationHandler.CreateLocation).Methods("POST")
    api.HandleFunc("/locations/{id}", locationHandler.GetLocation).Methods("GET")
    api.HandleFunc("/locations/{id}", locationHandler.UpdateLocation).Methods("PUT")
    api.HandleFunc("/locations/{id}", locationHandler.DeleteLocation).Methods("DELETE")

    // Rota de reset (apenas desenvolvimento)
    api.HandleFunc("/reset", resetHandler.Reset).Methods("GET")
    
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    log.Printf("Servidor rodando na porta %s", port)
    log.Printf("Health check disponível em: http://localhost:%s/health", port)
    log.Printf("API disponível em: http://localhost:%s/api/v1", port)
    log.Fatal(http.ListenAndServe(":"+port, r))
}
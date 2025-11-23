package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/prateekkhenedcodes/chirpy_2/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQ            *database.Queries
	platform       string
	jwtSecret      string
	polkaKey       string
}

func main() {
	const filepathRoot = "."
	const port = "8080"

	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	jwtSecret := os.Getenv("JWT_SECRET")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Println(err)
	}

	apicfg := &apiConfig{}

	apicfg.dbQ = database.New(db)
	apicfg.platform = os.Getenv("PLATFORM")
	apicfg.jwtSecret = jwtSecret
	apicfg.polkaKey = os.Getenv("POLKA_KEY")

	mux := http.NewServeMux()
	fsHandle := apicfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot))))
	mux.Handle("/app/", fsHandle)

	mux.HandleFunc("GET /api/healthz", ReadinessHandler)
	mux.HandleFunc("GET /admin/metrics", apicfg.CountHandler)
	mux.HandleFunc("POST /admin/reset", apicfg.Reset)
	// mux.HandleFunc("POST /api/validate_chirp", handlerChirpsValidate)
	mux.HandleFunc("POST /api/users", apicfg.handlerUsersCreate)
	mux.HandleFunc("POST /api/chirps", apicfg.handlerChirpsCreate)
	mux.HandleFunc("GET /api/chirps", apicfg.handlerChirpsListAll)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apicfg.handlerChirp)
	mux.HandleFunc("POST /api/login", apicfg.login)
	mux.HandleFunc("POST /api/refresh", apicfg.refresh)
	mux.HandleFunc("POST /api/revoke", apicfg.revoke)
	mux.HandleFunc("PUT /api/users", apicfg.updatePassEmail)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apicfg.deleteChirp)
	mux.HandleFunc("POST /api/polka/webhooks", apicfg.webHookChirp)

	srv := http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(srv.ListenAndServe())
}

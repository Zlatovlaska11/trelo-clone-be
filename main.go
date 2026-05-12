package main

import (
	"log"
	"net/http"
	"trello-be/db"
	"trello-be/handlers"
	"trello-be/store"
)

func main() {
	conn, err := db.Connect()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer conn.Close()

	if err := conn.Ping(); err != nil {
		log.Fatalf("database unreachable: %v", err)
	}

	s := store.New(conn)
	if err := s.Migrate(); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	columns := handlers.NewColumnHandler(s)
	tasks := handlers.NewTaskHandler(s)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/columns", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			columns.List(w, r)
		case http.MethodPost:
			columns.Create(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// PATCH /api/columns/:id  |  DELETE /api/columns/:id
	mux.HandleFunc("/api/columns/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			columns.Update(w, r)
		case http.MethodDelete:
			columns.Delete(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			tasks.List(w, r)
		case http.MethodPost:
			tasks.Create(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// GET /api/tasks/:id  |  PATCH /api/tasks/:id  |  DELETE /api/tasks/:id
	mux.HandleFunc("/api/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			tasks.Get(w, r)
		case http.MethodPatch:
			tasks.Update(w, r)
		case http.MethodDelete:
			tasks.Delete(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	cors := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", cors(mux)))
}

package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type BookRequest struct {
	Performance string  `json:"performance"`
	Seat        string  `json:"seat"`
	Email       string  `json:"email"`
	Price       float64 `json:"price"`
}

type TicketResponse struct {
	ID          int     `json:"id"`
	Performance string  `json:"performance"`
	Seat        string  `json:"seat"`
	Email       string  `json:"email"`
	Price       float64 `json:"price"`
	Status      string  `json:"status"`
}

func bookHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req BookRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		if req.Performance == "" || req.Seat == "" || req.Email == "" || req.Price <= 0 {
			http.Error(w, `{"error":"missing fields"}`, http.StatusBadRequest)
			return
		}

		var exists bool
		if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM tickets WHERE performance=? AND seat=?)", req.Performance, req.Seat).Scan(&exists); err != nil {
			http.Error(w, `{"error":"db error"}`, http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, `{"error":"seat already booked"}`, http.StatusConflict)
			return
		}

		var id int
		if err := db.QueryRow("INSERT INTO tickets (performance, seat, email, price) VALUES (?,?,?,?) RETURNING id",
			req.Performance, req.Seat, req.Email, req.Price).Scan(&id); err != nil {
			http.Error(w, `{"error":"insert failed"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(TicketResponse{
			ID: id, Performance: req.Performance, Seat: req.Seat,
			Email: req.Email, Price: req.Price, Status: "booked",
		})
	}
}

func getHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var t TicketResponse
		if err := db.QueryRow("SELECT id, performance, seat, email, price FROM tickets WHERE id=?", id).
			Scan(&t.ID, &t.Performance, &t.Seat, &t.Email, &t.Price); err != nil {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		t.Status = "booked"
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(t)
	}
}

func main() {
	// 🔹 ПОДКЛЮЧЕНИЕ К SQLITE
	db, err := sql.Open("sqlite", "theater.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatal("❌ DB open failed:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("❌ DB ping failed:", err)
	}
	log.Println("✅ Connected to SQLite")

	// 🔹 СОЗДАНИЕ ТАБЛИЦЫ
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS tickets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		performance TEXT NOT NULL,
		seat TEXT NOT NULL,
		email TEXT NOT NULL,
		price REAL NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		log.Fatal("❌ Table create failed:", err)
	}

	// 🔹 РОУТЕР
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("OK")) })
	r.Post("/book", bookHandler(db))
	r.Get("/ticket/{id}", getHandler(db))

	// 🔹 ЗАПУСК НА ПОРТУ 8081
	log.Println("🎭 Server starting on :8081")
	if err := http.ListenAndServe(":8081", r); err != nil {
		log.Fatal(err)
	}
}
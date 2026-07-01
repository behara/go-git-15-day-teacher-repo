package app

import (
    "encoding/json"
    "log/slog"
    "net/http"
    "strings"
    "sync"
    "time"
)

type Task struct {
    ID        int       `json:"id"`
    Title     string    `json:"title"`
    Done      bool      `json:"done"`
    CreatedAt time.Time `json:"created_at"`
}

type Store struct {
    mu     sync.Mutex
    nextID int
    tasks  []Task
}

func NewStore() *Store { return &Store{nextID: 1, tasks: []Task{}} }

func (s *Store) Create(title string) Task {
    s.mu.Lock()
    defer s.mu.Unlock()
    task := Task{ID: s.nextID, Title: title, CreatedAt: time.Now().UTC()}
    s.nextID++
    s.tasks = append(s.tasks, task)
    return task
}

func (s *Store) List() []Task {
    s.mu.Lock()
    defer s.mu.Unlock()
    out := make([]Task, len(s.tasks))
    copy(out, s.tasks)
    return out
}

func NewRouter(logger *slog.Logger) http.Handler {
    mux := http.NewServeMux()
    store := NewStore()

    mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
    })

    mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, http.StatusOK, store.List())
    })

    mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
        var req struct{ Title string `json:"title"` }
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
            return
        }
        req.Title = strings.TrimSpace(req.Title)
        if req.Title == "" {
            writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
            return
        }
        task := store.Create(req.Title)
        logger.Info("task created", "id", task.ID)
        writeJSON(w, http.StatusCreated, task)
    })

    return requestLogger(logger, mux)
}

func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        logger.Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
    })
}

func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(v)
}

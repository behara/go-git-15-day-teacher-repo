package app

import (
    "bytes"
    "log/slog"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestCreateAndListTasks(t *testing.T) {
    router := NewRouter(slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)))

    req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"title":"write tests"}`))
    req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder()
    router.ServeHTTP(rec, req)
    if rec.Code != http.StatusCreated {
        t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
    }

    listReq := httptest.NewRequest(http.MethodGet, "/tasks", nil)
    listRec := httptest.NewRecorder()
    router.ServeHTTP(listRec, listReq)
    if listRec.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", listRec.Code)
    }
}

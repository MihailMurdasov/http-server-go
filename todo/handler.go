package todo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxRequestBodySize = 1 << 20

type Handler struct {
	storage *Storage
	timeout time.Duration
}

func NewHandler(storage *Storage) http.Handler {
	if storage == nil {
		storage = NewStorage()
	}

	return withLogging(&Handler{
		storage: storage,
		timeout: 5 * time.Second,
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func (handler *Handler) ServeHTTP(write http.ResponseWriter, read *http.Request) {
	ctx, cancel := context.WithTimeout(read.Context(), handler.timeout)
	defer cancel()
	read = read.WithContext(ctx)

	switch {
	case read.URL.Path == "/todos" && read.Method == http.MethodPost:
		handler.create(write, read)
	case read.URL.Path == "/todos" && read.Method == http.MethodGet:
		handler.list(write, read)
	case read.URL.Path == "/todos":
		methodNotAllowed(write, http.MethodGet, http.MethodPost)
	case strings.HasPrefix(read.URL.Path, "/todos/"):
		handler.todoByID(write, read)
	default:
		errorJSON(write, http.StatusNotFound, "Not found.")
	}
}

func (handler *Handler) todoByID(write http.ResponseWriter, read *http.Request) {
	id, ok := parseID(write, read.URL.Path)
	if !ok {
		return
	}

	switch read.Method {
	case http.MethodGet:
		handler.get(write, read, id)
	case http.MethodPut:
		handler.update(write, read, id)
	case http.MethodDelete:
		handler.delete(write, read, id)
	default:
		methodNotAllowed(write, http.MethodGet, http.MethodPut, http.MethodDelete)
	}
}

func (handler *Handler) create(write http.ResponseWriter, read *http.Request) {
	var input Todo
	if err := decodeJSON(write, read, &input); err != nil {
		errorJSON(write, http.StatusBadRequest, err.Error())
		return
	}

	created, err := handler.storage.Create(read.Context(), input)
	if err != nil {
		respondStorageError(write, err)
		return
	}

	write.Header().Set("Location", fmt.Sprintf("/todos/%d", created.ID))
	writeJSON(write, http.StatusCreated, created)
}

func (handler *Handler) list(write http.ResponseWriter, read *http.Request) {
	items, err := handler.storage.List(read.Context())
	if err != nil {
		respondStorageError(write, err)
		return
	}
	writeJSON(write, http.StatusOK, items)
}

func (handler *Handler) get(write http.ResponseWriter, read *http.Request, id int) {
	item, err := handler.storage.Get(read.Context(), id)
	if err != nil {
		respondStorageError(write, err)
		return
	}
	writeJSON(write, http.StatusOK, item)
}

func (handler *Handler) update(write http.ResponseWriter, read *http.Request, id int) {
	var input Todo
	if err := decodeJSON(write, read, &input); err != nil {
		errorJSON(write, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := handler.storage.Update(read.Context(), id, input)
	if err != nil {
		respondStorageError(write, err)
		return
	}
	writeJSON(write, http.StatusOK, updated)
}

func (handler *Handler) delete(write http.ResponseWriter, read *http.Request, id int) {
	if err := handler.storage.Delete(read.Context(), id); err != nil {
		respondStorageError(write, err)
		return
	}
	write.WriteHeader(http.StatusNoContent)
}

func writeJSON(write http.ResponseWriter, status int, payload any) {
	write.Header().Set("Content-Type", "application/json; charset=utf-8")
	write.WriteHeader(status)
	if status == http.StatusNoContent || payload == nil {
		return
	}
	_ = json.NewEncoder(write).Encode(payload)
}

func errorJSON(write http.ResponseWriter, status int, message string) {
	writeJSON(write, status, map[string]string{"error": message})
}

func respondStorageError(write http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidTask):
		errorJSON(write, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		errorJSON(write, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrDuplicateID):
		errorJSON(write, http.StatusConflict, err.Error())
	case errors.Is(err, context.Canceled):
		errorJSON(write, http.StatusRequestTimeout, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		errorJSON(write, http.StatusGatewayTimeout, "request timeout")
	default:
		errorJSON(write, http.StatusInternalServerError, "internal server error")
	}
}

func parseID(write http.ResponseWriter, path string) (int, bool) {
	idPart := strings.TrimPrefix(path, "/todos/")
	if idPart == "" || strings.Contains(idPart, "/") {
		errorJSON(write, http.StatusNotFound, "Not found")
		return 0, false
	}

	id, err := strconv.Atoi(idPart)
	if err != nil || id <= 0 {
		errorJSON(write, http.StatusBadRequest, "Invalid todo id")
		return 0, false
	}
	return id, true
}

func decodeJSON(write http.ResponseWriter, read *http.Request, dst any) error {
	read.Body = http.MaxBytesReader(write, read.Body, maxRequestBodySize)
	defer read.Body.Close()

	decoder := json.NewDecoder(read.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("Invalid request body: %w", err)
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("Request body must contain a single JSON object")
	}
	return nil
}

func methodNotAllowed(write http.ResponseWriter, allowed ...string) {
	write.Header().Set("Allow", strings.Join(allowed, ", "))
	errorJSON(write, http.StatusMethodNotAllowed, "Method not allowed")
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(write http.ResponseWriter, read *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: write, status: http.StatusOK}
		next.ServeHTTP(rw, read)
		log.Printf("%s %s %d %s", read.Method, read.URL.Path, rw.status, time.Since(start))
	})
}

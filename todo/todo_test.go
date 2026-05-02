package todo

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer() http.Handler {
	return NewHandler(NewStorage())
}

func doRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	reqrec := httptest.NewRecorder()
	handler.ServeHTTP(reqrec, request)
	return reqrec
}

// Успешное создание задачи и проверка корректности ответа
func TestCreateTodo(t *testing.T) {
	handler := newTestServer()

	reqrec := doRequest(handler, http.MethodPost, "/todos", `{"title":"Купить хлеб", "description":"1шт", "completed":false}`)

	if reqrec.Code != http.StatusCreated {
		t.Fatalf("Expected status %d, got %d; body: %s", http.StatusCreated, reqrec.Code, reqrec.Body.String())
	}

	if reqrec.Header().Get("Location") != "/todos/1" {
		t.Fatalf("Expected Location /todos/1, got %q", reqrec.Header().Get("Location"))
	}

	var got Todo
	if err := json.NewDecoder(reqrec.Body).Decode(&got); err != nil {
		t.Fatalf("Decode response: %v", err)
	}
	if got.ID != 1 || got.Title != "Купить хлеб" || got.Description != "1шт" || got.Completed != false {
		t.Fatalf("Unexpected todo: %+v", got)
	}
}

// Пустой заголовок, ошибка 400
func TestCreateTodoValidationError(t *testing.T) {
	handler := newTestServer()

	reqrec := doRequest(handler, http.MethodPost, "/todos", `{"title":"   ", "description":"empty title"}`)
	if reqrec.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d; body: %s", http.StatusBadRequest, reqrec.Code, reqrec.Body.String())
	}
}

// Дубликат ID, ошибка 409
func TestCreateTodoDuplicateID(t *testing.T) {
	handler := newTestServer()

	first := doRequest(handler, http.MethodPost, "/todos", `{"id":10,"title":"First"}`)
	if first.Code != http.StatusCreated {
		t.Fatalf("Expected first create status %d, got %d; body: %s", http.StatusCreated, first.Code, first.Body.String())
	}

	second := doRequest(handler, http.MethodPost, "/todos", `{"id":10,"title":"Second"}`)
	if second.Code != http.StatusConflict {
		t.Fatalf("Expected duplicate status %d, got %d; body: %s", http.StatusConflict, second.Code, second.Body.String())
	}
}

// Синтаксически неверный JSON, ошибка 400
func TestCreateInvalidJSON(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodPost, "/todos", `{title: "bad"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

// Неизвестное поле JSON, ошибка 400
func TestCreateUnknownField(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodPost, "/todos", `{"title":"ok","extra":"field"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

// Несколько JSON объектов в теле, ошибка 400
func TestCreateMultipleJSONObjects(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodPost, "/todos", `{"title":"1"}{"title":"2"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

// Большое тело запроса, ошибка 400
func TestCreateTooLargeBody(t *testing.T) {
	handler := newTestServer()
	largeBody := `{"title":"` + strings.Repeat("x", 1<<20) + `"}`
	rec := doRequest(handler, http.MethodPost, "/todos", largeBody)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

// Успешное получение существующей задачи
func TestGetTodoFound(t *testing.T) {
	handler := newTestServer()
	doRequest(handler, http.MethodPost, "/todos", `{"title":"Found"}`)

	rec := doRequest(handler, http.MethodGet, "/todos/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var got Todo
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.ID != 1 || got.Title != "Found" {
		t.Fatalf("unexpected todo: %+v", got)
	}
}

// Несуществующая задача, ошибка 404
func TestGetTodoNotFound(t *testing.T) {
	handler := newTestServer()

	reqrec := doRequest(handler, http.MethodGet, "/todos/404", "")
	if reqrec.Code != http.StatusNotFound {
		t.Fatalf("Expected status %d, got %d; body: %s", http.StatusNotFound, reqrec.Code, reqrec.Body.String())
	}
}

// ID 0, ошибка 400
func TestGetTodoZeroId(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodGet, "/todos/0", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

// Буквенный ID, ошибка 400
func TestGetTodoAlphabeticId(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodGet, "/todos/abc", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

// Лишний сегмент пути после ID, ошибка 404
func TestGetTodoExtraPath(t *testing.T) {
	handler := newTestServer()
	doRequest(handler, http.MethodPost, "/todos", `{"title":"exists"}`)
	rec := doRequest(handler, http.MethodGet, "/todos/1/extra", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

// GET по пути /todos/ без ID, ошибка 404
func TestGetTodoEmptyId(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodGet, "/todos/", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

// Получение списка задач и сортировка по возрастанию ID
func TestListTodos(t *testing.T) {
	handler := newTestServer()

	_ = doRequest(handler, http.MethodPost, "/todos", `{"id":2,"title":"Task 2"}`)
	_ = doRequest(handler, http.MethodPost, "/todos", `{"id":1,"title":"Task 1"}`)

	reqrec := doRequest(handler, http.MethodGet, "/todos", "")
	if reqrec.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d; body: %s", http.StatusOK, reqrec.Code, reqrec.Body.String())
	}

	var got []Todo
	if err := json.NewDecoder(reqrec.Body).Decode(&got); err != nil {
		t.Fatalf("Decode response: %v", err)
	}
	if len(got) != 2 || got[0].ID != 1 || got[1].ID != 2 {
		t.Fatalf("Expected sorted todos by id, got %+v", got)
	}
}

// Получение пустого списка задач, статус 200
func TestListEmptyTodos(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodGet, "/todos", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var got []Todo
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty list, got %d items", len(got))
	}
}

// Успешное обновление задачи (игнорирование ID в теле, сохранение ID из пути)
func TestUpdateTodo(t *testing.T) {
	handler := newTestServer()

	_ = doRequest(handler, http.MethodPost, "/todos", `{"title":"Old"}`)
	reqrec := doRequest(handler, http.MethodPut, "/todos/1", `{"id":99,"title":"New","description":"Updated","completed":true}`)

	if reqrec.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d; body: %s", http.StatusOK, reqrec.Code, reqrec.Body.String())
	}

	var got Todo
	if err := json.NewDecoder(reqrec.Body).Decode(&got); err != nil {
		t.Fatalf("Decode response: %v", err)
	}
	if got.ID != 1 || got.Title != "New" || !got.Completed {
		t.Fatalf("Unexpected updated todo: %+v", got)
	}
}

// Обновление несуществующей задачи, ошибка 404
func TestUpdateNotFound(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodPut, "/todos/999", `{"title":"123"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

// Успешное удаление задачи и её отсутствие после удаления
func TestDeleteTodo(t *testing.T) {
	handler := newTestServer()

	_ = doRequest(handler, http.MethodPost, "/todos", `{"title":"123"}`)
	deleted := doRequest(handler, http.MethodDelete, "/todos/1", "")
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("Expected status %d, got %d; body: %s", http.StatusNoContent, deleted.Code, deleted.Body.String())
	}

	got := doRequest(handler, http.MethodGet, "/todos/1", "")
	if got.Code != http.StatusNotFound {
		t.Fatalf("Expected status %d after delete, got %d; body: %s", http.StatusNotFound, got.Code, got.Body.String())
	}
}

// Удаление несуществующей задачи, ошибка 404
func TestDeleteNotFound(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodDelete, "/todos/999", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

// Запрещённые методы на /todos возвращают 405 и правильный Allow заголовок
func TestMethodNotAllowedOnTodosRoot(t *testing.T) {
	handler := newTestServer()
	methods := []string{http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions, http.MethodHead}
	for _, method := range methods {
		rec := doRequest(handler, method, "/todos", "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /todos: expected status %d, got %d; body: %s", method, http.StatusMethodNotAllowed, rec.Code, rec.Body.String())
		}
		allow := rec.Header().Get("Allow")
		if allow != "GET, POST" {
			t.Fatalf("%s /todos: expected Allow header 'GET, POST', got %q", method, allow)
		}
	}
}

// Запрещённые методы на /todos/{id} возвращают 405 и правильный Allow заголовок
func TestMethodNotAllowedOnTodosID(t *testing.T) {
	handler := newTestServer()
	doRequest(handler, http.MethodPost, "/todos", `{"title":"123"}`)

	methods := []string{http.MethodPost, http.MethodPatch, http.MethodOptions, http.MethodHead}
	for _, method := range methods {
		rec := doRequest(handler, method, "/todos/1", "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /todos/1: expected status %d, got %d; body: %s", method, http.StatusMethodNotAllowed, rec.Code, rec.Body.String())
		}
		allow := rec.Header().Get("Allow")
		if allow != "GET, PUT, DELETE" {
			t.Fatalf("%s /todos/1: expected Allow header 'GET, PUT, DELETE', got %q", method, allow)
		}
	}
}

// Отменённый до начала обработки контекст приводит к 408
func TestContextCancelled(t *testing.T) {
	handler := newTestServer()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title":"test"}`))
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestTimeout {
		t.Fatalf("expected status %d (Request Timeout), got %d; body: %s",
			http.StatusRequestTimeout, rec.Code, rec.Body.String())
	}
}

// Превышение дедлайна контекста возвращает 504
func TestContextDeadlineExceeded(t *testing.T) {
	handler := newTestServer()
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title":"test"}`))
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected status %d (Gateway Timeout), got %d; body: %s",
			http.StatusGatewayTimeout, rec.Code, rec.Body.String())
	}
}

// Неизвестный путь, ошибка 404
func TestUnknownPath(t *testing.T) {
	handler := newTestServer()
	rec := doRequest(handler, http.MethodGet, "/foo", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

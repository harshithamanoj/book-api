package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	healthHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
}

func TestBooksHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	recorder := httptest.NewRecorder()

	booksHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
}

func TestBookByIDHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/books/1", nil)
	recorder := httptest.NewRecorder()

	bookByIDHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
}

func TestBookByIDNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/books/999", nil)
	recorder := httptest.NewRecorder()

	bookByIDHandler(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", recorder.Code)
	}
}

func TestBookByIDInvalid(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/books/abc", nil)
	recorder := httptest.NewRecorder()

	bookByIDHandler(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", recorder.Code)
	}
}

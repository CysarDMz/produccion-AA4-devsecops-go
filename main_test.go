package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	// Simulamos una petición falsa a la ruta /health
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()

	// Ejecutamos nuestra función real con esa petición falsa
	healthHandler(rr, req)

	// Comprobamos que devolvió un código 200 (OK)
	if rr.Code != http.StatusOK {
		t.Errorf("se esperaba status %d, se obtuvo %d", http.StatusOK, rr.Code)
	}

	// Comprobamos que el texto devuelto es exactamente el que esperamos
	expected := "{\"status\":\"error\"}\n"
	if rr.Body.String() != expected {
		t.Errorf("se esperaba %q, se obtuvo %q", expected, rr.Body.String())
	}
}

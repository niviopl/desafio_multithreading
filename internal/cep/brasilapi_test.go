package cep

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBrasilAPIClient_Fetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"cep": "01310930",
			"state": "SP",
			"city": "São Paulo",
			"neighborhood": "Bela Vista",
			"street": "Avenida Paulista"
		}`))
	}))
	defer server.Close()

	client := NewBrasilAPIClient(server.Client())
	client.baseURL = server.URL

	addr, err := client.Fetch(context.Background(), "01310-930")
	if err != nil {
		t.Fatalf("Fetch() erro inesperado: %v", err)
	}

	if addr.Source != "BrasilAPI" {
		t.Errorf("Source = %q, esperado 'BrasilAPI'", addr.Source)
	}
	if addr.Logradouro != "Avenida Paulista" {
		t.Errorf("Logradouro = %q, esperado 'Avenida Paulista'", addr.Logradouro)
	}
	if addr.UF != "SP" {
		t.Errorf("UF = %q, esperado 'SP'", addr.UF)
	}
}

func TestBrasilAPIClient_Fetch_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewBrasilAPIClient(server.Client())
	client.baseURL = server.URL

	_, err := client.Fetch(context.Background(), "00000000")
	if err == nil {
		t.Fatal("esperava erro para status 404, obteve nil")
	}
}

package cep

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestViaCEPClient_Fetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"cep": "01310-930",
			"logradouro": "Avenida Paulista",
			"bairro": "Bela Vista",
			"localidade": "São Paulo",
			"uf": "SP"
		}`))
	}))
	defer server.Close()

	client := NewViaCEPClient(server.Client())
	client.baseURL = server.URL

	addr, err := client.Fetch(context.Background(), "01310-930")
	if err != nil {
		t.Fatalf("Fetch() erro inesperado: %v", err)
	}

	if addr.Source != "ViaCEP" {
		t.Errorf("Source = %q, esperado 'ViaCEP'", addr.Source)
	}
	if addr.Bairro != "Bela Vista" {
		t.Errorf("Bairro = %q, esperado 'Bela Vista'", addr.Bairro)
	}
}

func TestViaCEPClient_Fetch_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"erro": true}`))
	}))
	defer server.Close()

	client := NewViaCEPClient(server.Client())
	client.baseURL = server.URL

	_, err := client.Fetch(context.Background(), "00000000")
	if err == nil {
		t.Fatal("esperava erro para cep inexistente ('erro': true), obteve nil")
	}
}

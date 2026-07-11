package cep

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const brasilAPIBaseURL = "https://brasilapi.com.br/api/cep/v1"

// BrasilAPIClient consulta o serviço https://brasilapi.com.br/api/cep/v1/{cep}.
type BrasilAPIClient struct {
	httpClient *http.Client
	baseURL    string
}

// NewBrasilAPIClient cria um client para a BrasilAPI usando o *http.Client informado.
func NewBrasilAPIClient(httpClient *http.Client) *BrasilAPIClient {
	return &BrasilAPIClient{httpClient: httpClient, baseURL: brasilAPIBaseURL}
}

func (c *BrasilAPIClient) Name() string {
	return "BrasilAPI"
}

func (c *BrasilAPIClient) Fetch(ctx context.Context, cepStr string) (Address, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, Normalize(cepStr))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Address{}, fmt.Errorf("brasilapi: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Address{}, fmt.Errorf("brasilapi: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Address{}, fmt.Errorf("brasilapi: status %d", resp.StatusCode)
	}

	var raw struct {
		CEP          string `json:"cep"`
		State        string `json:"state"`
		City         string `json:"city"`
		Neighborhood string `json:"neighborhood"`
		Street       string `json:"street"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return Address{}, fmt.Errorf("brasilapi: %w", err)
	}

	return Address{
		CEP:        raw.CEP,
		Logradouro: raw.Street,
		Bairro:     raw.Neighborhood,
		Localidade: raw.City,
		UF:         raw.State,
		Source:     c.Name(),
	}, nil
}

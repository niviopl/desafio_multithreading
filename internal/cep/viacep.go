package cep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

const viaCEPBaseURL = "http://viacep.com.br/ws"

// ViaCEPClient consulta o serviço http://viacep.com.br/ws/{cep}/json/.
type ViaCEPClient struct {
	httpClient *http.Client
	baseURL    string
}

// NewViaCEPClient cria um client para o ViaCEP usando o *http.Client informado.
func NewViaCEPClient(httpClient *http.Client) *ViaCEPClient {
	return &ViaCEPClient{httpClient: httpClient, baseURL: viaCEPBaseURL}
}

func (c *ViaCEPClient) Name() string {
	return "ViaCEP"
}

func (c *ViaCEPClient) Fetch(ctx context.Context, cepStr string) (Address, error) {
	url := fmt.Sprintf("%s/%s/json/", c.baseURL, Normalize(cepStr))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Address{}, fmt.Errorf("viacep: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Address{}, fmt.Errorf("viacep: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Address{}, fmt.Errorf("viacep: status %d", resp.StatusCode)
	}

	var raw struct {
		CEP        string `json:"cep"`
		Logradouro string `json:"logradouro"`
		Bairro     string `json:"bairro"`
		Localidade string `json:"localidade"`
		UF         string `json:"uf"`
		Erro       bool   `json:"erro"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return Address{}, fmt.Errorf("viacep: %w", err)
	}
	if raw.Erro {
		return Address{}, errors.New("viacep: cep não encontrado")
	}

	return Address{
		CEP:        raw.CEP,
		Logradouro: raw.Logradouro,
		Bairro:     raw.Bairro,
		Localidade: raw.Localidade,
		UF:         raw.UF,
		Source:     c.Name(),
	}, nil
}

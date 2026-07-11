// Package cep consulta serviços de CEP concorrentemente, retornando a
// resposta da API mais rápida e descartando a mais lenta.
package cep

import (
	"context"
	"regexp"
)

// Address representa o endereço normalizado, independente da API de origem.
type Address struct {
	CEP        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	UF         string `json:"uf"`
	Source     string `json:"source"`
}

// Client é implementado por cada integração com uma API de CEP.
type Client interface {
	// Name identifica a API para fins de log/output (ex: "BrasilAPI", "ViaCEP").
	Name() string
	// Fetch busca o endereço do CEP informado, respeitando o cancelamento do ctx.
	Fetch(ctx context.Context, cep string) (Address, error)
}

var digitsOnly = regexp.MustCompile(`\D`)

// Normalize remove qualquer caractere não numérico de um CEP (ex: "01310-930" -> "01310930").
func Normalize(cep string) string {
	return digitsOnly.ReplaceAllString(cep, "")
}

// Valid retorna true se o CEP normalizado possuir exatamente 8 dígitos.
func Valid(cep string) bool {
	return len(Normalize(cep)) == 8
}

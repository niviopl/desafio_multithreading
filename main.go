// Command desafio-multithreading consulta um CEP simultaneamente na
// BrasilAPI e no ViaCEP, exibindo o resultado da API que responder primeiro.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"desafio-multithreading/internal/cep"
)

const requestTimeout = 1 * time.Second

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr *os.File) error {
	if len(args) != 1 {
		return errors.New("uso: desafio-multithreading <CEP>")
	}

	if !cep.Valid(args[0]) {
		return fmt.Errorf("cep inválido: %q (informe 8 dígitos, ex: 01310930)", args[0])
	}

	httpClient := &http.Client{Timeout: requestTimeout}
	clients := []cep.Client{
		cep.NewBrasilAPIClient(httpClient),
		cep.NewViaCEPClient(httpClient),
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	start := time.Now()
	addr, err := cep.Race(ctx, args[0], clients)
	elapsed := time.Since(start)

	if err != nil {
		return fmt.Errorf("%w (após %s)", err, elapsed.Round(time.Millisecond))
	}

	fmt.Fprintf(stdout, "API vencedora: %s (%s)\n", addr.Source, elapsed.Round(time.Millisecond))
	fmt.Fprintf(stdout, "CEP:           %s\n", addr.CEP)
	fmt.Fprintf(stdout, "Logradouro:    %s\n", addr.Logradouro)
	fmt.Fprintf(stdout, "Bairro:        %s\n", addr.Bairro)
	fmt.Fprintf(stdout, "Cidade:        %s\n", addr.Localidade)
	fmt.Fprintf(stdout, "UF:            %s\n", addr.UF)

	return nil
}

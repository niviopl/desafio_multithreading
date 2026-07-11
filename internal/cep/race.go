package cep

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ErrNoResult indica que todos os clients falharam antes do timeout do ctx.
var ErrNoResult = errors.New("nenhuma API retornou um resultado válido")

type result struct {
	address Address
	err     error
}

// Race dispara a busca do CEP em todos os clients simultaneamente (uma
// goroutine por client) e retorna o primeiro resultado bem-sucedido.
//
// As respostas mais lentas são descartadas: assim que um client responde
// com sucesso, o resultado é retornado imediatamente sem esperar os demais.
// Se o client mais rápido falhar, a próxima resposta bem-sucedida (dentro
// do prazo do ctx) ainda é considerada. Se o ctx expirar antes de qualquer
// sucesso, o erro de timeout do ctx é retornado.
func Race(ctx context.Context, cepStr string, clients []Client) (Address, error) {
	if !Valid(cepStr) {
		return Address{}, fmt.Errorf("cep inválido: %q", cepStr)
	}

	resultCh := make(chan result, len(clients))

	var wg sync.WaitGroup
	for _, client := range clients {
		wg.Add(1)
		go func(c Client) {
			defer wg.Done()
			addr, err := c.Fetch(ctx, cepStr)
			if err != nil {
				err = fmt.Errorf("%s: %w", c.Name(), err)
			}
			resultCh <- result{address: addr, err: err}
		}(client)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	var lastErr error
	for {
		select {
		case res, ok := <-resultCh:
			if !ok {
				if lastErr != nil {
					return Address{}, lastErr
				}
				return Address{}, ErrNoResult
			}
			if res.err != nil {
				lastErr = res.err
				continue
			}
			return res.address, nil
		case <-ctx.Done():
			return Address{}, fmt.Errorf("timeout: %w", ctx.Err())
		}
	}
}

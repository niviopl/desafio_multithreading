package cep

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeClient simula um client de CEP com latência e resultado configuráveis,
// permitindo testar a corrida entre goroutines sem depender de rede.
type fakeClient struct {
	name  string
	delay time.Duration
	addr  Address
	err   error
}

func (f fakeClient) Name() string { return f.name }

func (f fakeClient) Fetch(ctx context.Context, _ string) (Address, error) {
	select {
	case <-time.After(f.delay):
		return f.addr, f.err
	case <-ctx.Done():
		return Address{}, ctx.Err()
	}
}

const testCEP = "01310930"

func TestRace_ReturnsFastestSuccess(t *testing.T) {
	slow := fakeClient{name: "slow", delay: 50 * time.Millisecond, addr: Address{Source: "slow"}}
	fast := fakeClient{name: "fast", delay: 5 * time.Millisecond, addr: Address{Source: "fast"}}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	got, err := Race(ctx, testCEP, []Client{slow, fast})
	if err != nil {
		t.Fatalf("Race() erro inesperado: %v", err)
	}
	if got.Source != "fast" {
		t.Fatalf("esperava resultado do client 'fast', obteve %q", got.Source)
	}
}

func TestRace_FallsBackWhenFastestFails(t *testing.T) {
	fastButFails := fakeClient{name: "fast-fail", delay: 5 * time.Millisecond, err: errors.New("boom")}
	slowButSucceeds := fakeClient{name: "slow-ok", delay: 20 * time.Millisecond, addr: Address{Source: "slow-ok"}}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	got, err := Race(ctx, testCEP, []Client{fastButFails, slowButSucceeds})
	if err != nil {
		t.Fatalf("Race() erro inesperado: %v", err)
	}
	if got.Source != "slow-ok" {
		t.Fatalf("esperava resultado do client 'slow-ok', obteve %q", got.Source)
	}
}

func TestRace_TimeoutWhenAllTooSlow(t *testing.T) {
	slow1 := fakeClient{name: "slow1", delay: 200 * time.Millisecond, addr: Address{Source: "slow1"}}
	slow2 := fakeClient{name: "slow2", delay: 200 * time.Millisecond, addr: Address{Source: "slow2"}}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := Race(ctx, testCEP, []Client{slow1, slow2})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("esperava erro de timeout (context.DeadlineExceeded), obteve: %v", err)
	}
}

func TestRace_AllClientsFail(t *testing.T) {
	c1 := fakeClient{name: "c1", delay: 5 * time.Millisecond, err: errors.New("erro 1")}
	c2 := fakeClient{name: "c2", delay: 10 * time.Millisecond, err: errors.New("erro 2")}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err := Race(ctx, testCEP, []Client{c1, c2})
	if err == nil {
		t.Fatal("esperava erro quando todos os clients falham, obteve nil")
	}
}

func TestRace_InvalidCEP(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err := Race(ctx, "123", nil)
	if err == nil {
		t.Fatal("esperava erro para CEP inválido, obteve nil")
	}
}

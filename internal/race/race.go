package race

import (
	"context"
	"errors"
	"fmt"
	"time"

	"desafio2-multithreading-apis/internal/address"
)

const Timeout = time.Second

type Fetcher interface {
	FetchBrasilAPI(ctx context.Context, cep string) (address.Address, error)
	FetchViaCEP(ctx context.Context, cep string) (address.Address, error)
}

type Result struct {
	Source  address.Source
	Address address.Address
}

type apiResult struct {
	source  address.Source
	address address.Address
	err     error
}

func CEP(ctx context.Context, fetcher Fetcher, cep string) (Result, error) {
	results := make(chan apiResult, 2)

	go func() {
		addr, err := fetcher.FetchBrasilAPI(ctx, cep)
		results <- apiResult{source: address.SourceBrasilAPI, address: addr, err: err}
	}()

	go func() {
		addr, err := fetcher.FetchViaCEP(ctx, cep)
		results <- apiResult{source: address.SourceViaCEP, address: addr, err: err}
	}()

	var errorsCount int
	var errorsMessage []error

	for errorsCount < 2 {
		select {
		case <-ctx.Done():
			return Result{}, fmt.Errorf("timeout: nenhuma API respondeu em %s", Timeout)
		case result := <-results:
			if result.err == nil {
				return Result{Source: result.source, Address: result.address}, nil
			}

			errorsCount++
			errorsMessage = append(errorsMessage, fmt.Errorf("%s: %w", result.source, result.err))
		}
	}

	return Result{}, fmt.Errorf("nenhuma API retornou um endereco valido: %w", errors.Join(errorsMessage...))
}

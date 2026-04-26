package race

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"desafio2-multithreading-apis/internal/address"
	"desafio2-multithreading-apis/internal/client"
)

func TestCEPReturnsFastestAPI(t *testing.T) {
	t.Parallel()

	cepClient := client.New(
		time.Second,
		client.WithEndpoints("https://brasilapi.test/%s", "http://viacep.test/%s"),
		client.WithHTTPClient(&http.Client{
			Transport: fakeTransport{
				"brasilapi.test": {
					delay: 50 * time.Millisecond,
					body:  `{"cep":"01001000","state":"SP","city":"Sao Paulo","neighborhood":"Se","street":"Praca da Se"}`,
				},
				"viacep.test": {
					body: `{"cep":"01001-000","logradouro":"Praca da Se","bairro":"Se","localidade":"Sao Paulo","uf":"SP"}`,
				},
			},
		}),
	)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	result, err := CEP(ctx, cepClient, "01001000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Source != address.SourceViaCEP {
		t.Fatalf("source = %s, want %s", result.Source, address.SourceViaCEP)
	}

	if result.Address.City != "Sao Paulo" {
		t.Fatalf("city = %q, want Sao Paulo", result.Address.City)
	}
}

func TestCEPTimeout(t *testing.T) {
	t.Parallel()

	cepClient := client.New(
		time.Second,
		client.WithEndpoints("https://brasilapi.test/%s", "http://viacep.test/%s"),
		client.WithHTTPClient(&http.Client{
			Transport: fakeTransport{
				"brasilapi.test": {delay: 100 * time.Millisecond, body: `{}`},
				"viacep.test":    {delay: 100 * time.Millisecond, body: `{}`},
			},
		}),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := CEP(ctx, cepClient, "01001000")
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

type fakeTransport map[string]fakeResponse

type fakeResponse struct {
	delay      time.Duration
	statusCode int
	body       string
}

func (t fakeTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	response, ok := t[request.URL.Host]
	if !ok {
		return nil, fmt.Errorf("unexpected host: %s", request.URL.Host)
	}

	if response.delay > 0 {
		select {
		case <-time.After(response.delay):
		case <-request.Context().Done():
			return nil, request.Context().Err()
		}
	}

	statusCode := response.statusCode
	if statusCode == 0 {
		statusCode = http.StatusOK
	}

	return &http.Response{
		StatusCode: statusCode,
		Body:       io.NopCloser(strings.NewReader(response.body)),
		Header:     make(http.Header),
		Request:    request,
	}, nil
}

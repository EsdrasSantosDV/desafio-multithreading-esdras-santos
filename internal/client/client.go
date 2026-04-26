package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"desafio2-multithreading-apis/internal/address"
)

const (
	defaultBrasilAPIURL = "https://brasilapi.com.br/api/cep/v1/%s"
	defaultViaCEPURL    = "http://viacep.com.br/ws/%s/json/"
)

type Client struct {
	httpClient   *http.Client
	brasilAPIURL string
	viaCEPURL    string
}

type Option func(*Client)

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

func WithEndpoints(brasilAPIURL, viaCEPURL string) Option {
	return func(c *Client) {
		c.brasilAPIURL = brasilAPIURL
		c.viaCEPURL = viaCEPURL
	}
}

func New(timeout time.Duration, options ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
		brasilAPIURL: defaultBrasilAPIURL,
		viaCEPURL:    defaultViaCEPURL,
	}

	for _, option := range options {
		option(c)
	}

	return c
}

func (c *Client) FetchBrasilAPI(ctx context.Context, cep string) (address.Address, error) {
	endpoint := fmt.Sprintf(c.brasilAPIURL, cep)

	var response brasilAPIResponse
	if err := c.getJSON(ctx, endpoint, &response); err != nil {
		return address.Address{}, err
	}

	addr := address.Address{
		CEP:          response.CEP,
		Street:       response.Street,
		Neighborhood: response.Neighborhood,
		City:         response.City,
		State:        response.State,
	}

	if !addr.HasLocation() {
		return address.Address{}, errors.New("BrasilAPI retornou endereco vazio")
	}

	return addr, nil
}

func (c *Client) FetchViaCEP(ctx context.Context, cep string) (address.Address, error) {
	endpoint := fmt.Sprintf(c.viaCEPURL, cep)

	var response viaCEPResponse
	if err := c.getJSON(ctx, endpoint, &response); err != nil {
		return address.Address{}, err
	}

	if response.Error {
		return address.Address{}, errors.New("ViaCEP nao encontrou o CEP")
	}

	addr := address.Address{
		CEP:          strings.ReplaceAll(response.CEP, "-", ""),
		Street:       response.Street,
		Complement:   response.Complement,
		Neighborhood: response.Neighborhood,
		City:         response.City,
		State:        response.State,
	}

	if !addr.HasLocation() {
		return address.Address{}, errors.New("ViaCEP retornou endereco vazio")
	}

	return addr, nil
}

func (c *Client) getJSON(ctx context.Context, endpoint string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("criando requisicao: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("executando requisicao: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("status HTTP inesperado: %d", response.StatusCode)
	}

	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return fmt.Errorf("decodificando resposta: %w", err)
	}

	return nil
}

type brasilAPIResponse struct {
	CEP          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

type viaCEPResponse struct {
	CEP          string `json:"cep"`
	Street       string `json:"logradouro"`
	Complement   string `json:"complemento"`
	Neighborhood string `json:"bairro"`
	City         string `json:"localidade"`
	State        string `json:"uf"`
	Error        bool   `json:"erro"`
}

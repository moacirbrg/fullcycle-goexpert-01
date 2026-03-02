package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	_defaultPort   = "8080"
	_clientTimeout = 300 * time.Millisecond
	_outputFile    = "cotacao.txt"
)

func getServerURL() string {
	port := _defaultPort
	if p := os.Getenv("SERVER_PORT"); p != "" {
		port = p
	}
	return fmt.Sprintf("http://localhost:%s/cotacao", port)
}

type QuoteResponse struct {
	Bid string `json:"bid"`
}

func fetchQuote(ctx context.Context) (*QuoteResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, _clientTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, getServerURL(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var quote QuoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&quote); err != nil {
		return nil, err
	}

	return &quote, nil
}

func saveToFile(bid string) error {
	content := fmt.Sprintf("Dólar: %s", bid)
	return os.WriteFile(_outputFile, []byte(content), 0644)
}

func run() error {
	quote, err := fetchQuote(context.Background())
	if err != nil {
		return fmt.Errorf("buscar cotação: %w", err)
	}

	if err := saveToFile(quote.Bid); err != nil {
		return fmt.Errorf("salvar arquivo: %w", err)
	}

	fmt.Printf("Cotação salva com sucesso: Dólar: %s\n", quote.Bid)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

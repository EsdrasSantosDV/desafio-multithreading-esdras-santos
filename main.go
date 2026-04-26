package main

import (
	"context"
	"fmt"
	"os"

	"desafio2-multithreading-apis/internal/cep"
	"desafio2-multithreading-apis/internal/client"
	"desafio2-multithreading-apis/internal/race"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "uso: go run . <cep>\nexemplo: go run . 01001000\n")
		os.Exit(2)
	}

	normalizedCEP, err := cep.Normalize(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), race.Timeout)
	defer cancel()

	cepClient := client.New(race.Timeout)
	result, err := race.CEP(ctx, cepClient, normalizedCEP)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	fmt.Println(result.Address.Format(result.Source))
}

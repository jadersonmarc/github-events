package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/jadersonmarc/github-events/internal/client"
	"github.com/jadersonmarc/github-events/internal/service"
)

func main() {
	// 1. Validação de Argumentos
	if len(os.Args) < 2 {
		fmt.Println("Uso: github-activity <comando>")
		return
	}

	cmd := os.Args[1]

	// 2. Inicialização das dependências usando sua estrutura
	c := client.NewClient()
	svc := service.NewEventService(*c)

	// 3. Switch de comandos
	switch cmd {
	case "github-activity":
		// Chamamos o serviço que você criou
		events, err := svc.Get(context.Background())
		if err != nil {
			handleErr(err)
			return
		}

		// 4. Output no formato JSON (usando as structs do seu service)
		output, err := json.MarshalIndent(events, "", "  ")
		if err != nil {
			handleErr(fmt.Errorf("erro ao formatar saída: %w", err))
			return
		}

		fmt.Println(string(output))

	default:
		handleErr(fmt.Errorf("comando '%s' não suportado", cmd))
	}
}

// Sua função de erro ajustada
func handleErr(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
	}
}

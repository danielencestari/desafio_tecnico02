package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/danielencestari/desafio_tecnico02/internal/cli"
	"github.com/danielencestari/desafio_tecnico02/internal/report"
	"github.com/danielencestari/desafio_tecnico02/internal/tester"
)

func main() {
	// Configurar tratamento de sinais para cancelamento graceful
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Canal para capturar sinais do sistema
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Goroutine para tratar cancelamento
	go func() {
		<-sigChan
		fmt.Printf("\n🛑 Cancelamento solicitado. Finalizando teste...\n")
		cancel()
	}()

	// Executar aplicação principal
	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Erro: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	// Parse dos argumentos CLI
	parser := cli.NewParser()
	config, err := parser.Parse(os.Args[1:])
	if err != nil {
		return fmt.Errorf("erro no parse dos argumentos: %w", err)
	}

	// Criar load tester
	loadTester := tester.NewLoadTester(config)

	// Executar teste de carga
	result, err := loadTester.Run(ctx)
	if err != nil {
		return fmt.Errorf("erro durante execução do teste: %w", err)
	}

	// Gerar e salvar relatório
	reportGen := report.NewGenerator()
	filename, err := reportGen.GenerateAndSave(result)
	if err != nil {
		return fmt.Errorf("erro ao gerar relatório: %w", err)
	}

	fmt.Printf("\n🎉 Teste de carga concluído com sucesso!\n")
	fmt.Printf("📄 Relatório salvo em: %s\n", filename)

	return nil
}

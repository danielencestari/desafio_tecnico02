package cli

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"

	"github.com/danielencestari/desafio_tecnico02/pkg/models"
)

// Parser representa o parser de argumentos CLI
type Parser struct {
	flagSet *flag.FlagSet
}

// NewParser cria uma nova instância do parser CLI
func NewParser() *Parser {
	return &Parser{
		flagSet: flag.NewFlagSet("load-tester", flag.ExitOnError),
	}
}

// Parse faz o parsing dos argumentos CLI e retorna a configuração
func (p *Parser) Parse(args []string) (*models.Config, error) {
	// Criar novo FlagSet para cada parse (evita conflitos em testes)
	flagSet := flag.NewFlagSet("load-tester", flag.ExitOnError)
	
	var (
		urlFlag         = flagSet.String("url", "", "URL do serviço a ser testado (obrigatório)")
		requestsFlag    = flagSet.Int("requests", 0, "Número total de requests (obrigatório)")
		concurrencyFlag = flagSet.Int("concurrency", 0, "Número de chamadas simultâneas (obrigatório)")
		helpFlag        = flagSet.Bool("help", false, "Mostra esta mensagem de ajuda")
	)

	// Customizar mensagem de uso
	flagSet.Usage = func() {
		fmt.Fprintf(os.Stderr, "Load Tester - Sistema de Teste de Carga\n\n")
		fmt.Fprintf(os.Stderr, "Uso:\n")
		fmt.Fprintf(os.Stderr, "  %s --url=<URL> --requests=<N> --concurrency=<N>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Exemplo:\n")
		fmt.Fprintf(os.Stderr, "  %s --url=http://google.com --requests=1000 --concurrency=10\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Parâmetros:\n")
		flagSet.PrintDefaults()
	}

	// Parse dos argumentos
	err := flagSet.Parse(args)
	if err != nil {
		return nil, fmt.Errorf("erro ao fazer parse dos argumentos: %w", err)
	}

	// Se help foi solicitado, mostrar uso e sair
	if *helpFlag {
		flagSet.Usage()
		os.Exit(0)
	}

	// Criar configuração
	config := &models.Config{
		URL:         *urlFlag,
		Requests:    *requestsFlag,
		Concurrency: *concurrencyFlag,
	}

	// Validar configuração
	if err := p.validateConfig(config); err != nil {
		return nil, err
	}

	return config, nil
}

// validateConfig valida se a configuração está correta
func (p *Parser) validateConfig(config *models.Config) error {
	// Validar URL
	if config.URL == "" {
		return errors.New("parâmetro --url é obrigatório")
	}

	parsedURL, err := url.Parse(config.URL)
	if err != nil {
		return fmt.Errorf("URL inválida: %w", err)
	}

	if parsedURL.Scheme == "" {
		return errors.New("URL deve conter um esquema (http:// ou https://)")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("URL deve usar protocolo HTTP ou HTTPS")
	}

	if parsedURL.Host == "" {
		return errors.New("URL deve conter um host válido")
	}

	// Validar número de requests
	if config.Requests <= 0 {
		return errors.New("parâmetro --requests deve ser maior que 0")
	}

	if config.Requests > 1000000 {
		return errors.New("parâmetro --requests não pode ser maior que 1.000.000")
	}

	// Validar concorrência
	if config.Concurrency <= 0 {
		return errors.New("parâmetro --concurrency deve ser maior que 0")
	}

	if config.Concurrency > config.Requests {
		return errors.New("parâmetro --concurrency não pode ser maior que --requests")
	}

	if config.Concurrency > 1000 {
		return errors.New("parâmetro --concurrency não pode ser maior que 1.000")
	}

	return nil
}

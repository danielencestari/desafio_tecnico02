package unit

import (
	"testing"

	"github.com/danielencestari/desafio_tecnico02/internal/cli"
)

func TestParser_ValidConfig(t *testing.T) {
	parser := cli.NewParser()
	
	args := []string{
		"--url=http://example.com",
		"--requests=100",
		"--concurrency=10",
	}
	
	config, err := parser.Parse(args)
	
	if err != nil {
		t.Fatalf("Erro inesperado: %v", err)
	}
	
	if config.URL != "http://example.com" {
		t.Errorf("URL esperada: http://example.com, obtida: %s", config.URL)
	}
	
	if config.Requests != 100 {
		t.Errorf("Requests esperados: 100, obtidos: %d", config.Requests)
	}
	
	if config.Concurrency != 10 {
		t.Errorf("Concurrency esperada: 10, obtida: %d", config.Concurrency)
	}
}

func TestParser_InvalidURL(t *testing.T) {
	parser := cli.NewParser()
	
	testCases := []struct {
		name string
		args []string
	}{
		{
			name: "URL vazia",
			args: []string{"--requests=100", "--concurrency=10"},
		},
		{
			name: "URL sem esquema",
			args: []string{"--url=example.com", "--requests=100", "--concurrency=10"},
		},
		{
			name: "URL com esquema inválido",
			args: []string{"--url=ftp://example.com", "--requests=100", "--concurrency=10"},
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parser.Parse(tc.args)
			if err == nil {
				t.Errorf("Esperava erro para %s, mas não houve erro", tc.name)
			}
		})
	}
}

func TestParser_InvalidRequests(t *testing.T) {
	parser := cli.NewParser()
	
	testCases := []struct {
		name string
		args []string
	}{
		{
			name: "Requests zero",
			args: []string{"--url=http://example.com", "--requests=0", "--concurrency=10"},
		},
		{
			name: "Requests negativo",
			args: []string{"--url=http://example.com", "--requests=-1", "--concurrency=10"},
		},
		{
			name: "Requests muito alto",
			args: []string{"--url=http://example.com", "--requests=2000000", "--concurrency=10"},
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parser.Parse(tc.args)
			if err == nil {
				t.Errorf("Esperava erro para %s, mas não houve erro", tc.name)
			}
		})
	}
}

func TestParser_InvalidConcurrency(t *testing.T) {
	parser := cli.NewParser()
	
	testCases := []struct {
		name string
		args []string
	}{
		{
			name: "Concurrency zero",
			args: []string{"--url=http://example.com", "--requests=100", "--concurrency=0"},
		},
		{
			name: "Concurrency negativa",
			args: []string{"--url=http://example.com", "--requests=100", "--concurrency=-1"},
		},
		{
			name: "Concurrency maior que requests",
			args: []string{"--url=http://example.com", "--requests=10", "--concurrency=20"},
		},
		{
			name: "Concurrency muito alta",
			args: []string{"--url=http://example.com", "--requests=100", "--concurrency=2000"},
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parser.Parse(tc.args)
			if err == nil {
				t.Errorf("Esperava erro para %s, mas não houve erro", tc.name)
			}
		})
	}
}

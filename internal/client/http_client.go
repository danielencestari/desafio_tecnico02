package client

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielencestari/desafio_tecnico02/pkg/models"
)

// HTTPClient representa um cliente HTTP otimizado para testes de carga
type HTTPClient struct {
	client *http.Client
	url    string
}

// NewHTTPClient cria uma nova instância do cliente HTTP
func NewHTTPClient(url string) *HTTPClient {
	// Configurar cliente HTTP otimizado para testes de carga
	transport := &http.Transport{
		MaxIdleConns:       100,              // Pool de conexões idle
		MaxIdleConnsPerHost: 100,             // Conexões idle por host
		IdleConnTimeout:    90 * time.Second, // Timeout para conexões idle
		DisableKeepAlives:  false,            // Manter conexões vivas
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second, // Timeout de 30 segundos por request
	}

	return &HTTPClient{
		client: client,
		url:    url,
	}
}

// MakeRequest executa uma única requisição HTTP e retorna o resultado
func (c *HTTPClient) MakeRequest(ctx context.Context) *models.RequestResult {
	startTime := time.Now()
	
	// Criar request com context para cancelamento
	req, err := http.NewRequestWithContext(ctx, "GET", c.url, nil)
	if err != nil {
		return &models.RequestResult{
			StatusCode:   0,
			ResponseTime: time.Since(startTime),
			Error:        fmt.Sprintf("erro ao criar request: %v", err),
			Success:      false,
		}
	}

	// Adicionar User-Agent para identificar o load tester
	req.Header.Set("User-Agent", "Load-Tester/1.0")
	
	// Executar request
	resp, err := c.client.Do(req)
	responseTime := time.Since(startTime)
	
	if err != nil {
		return &models.RequestResult{
			StatusCode:   0,
			ResponseTime: responseTime,
			Error:        fmt.Sprintf("erro na requisição: %v", err),
			Success:      false,
		}
	}
	
	// Fechar body para liberar recursos
	defer resp.Body.Close()
	
	// Determinar se foi sucesso (status 2xx)
	success := resp.StatusCode >= 200 && resp.StatusCode < 300
	
	result := &models.RequestResult{
		StatusCode:   resp.StatusCode,
		ResponseTime: responseTime,
		Success:      success,
	}
	
	// Adicionar erro se não foi sucesso
	if !success {
		result.Error = fmt.Sprintf("status code não-sucesso: %d", resp.StatusCode)
	}
	
	return result
}

// Close fecha o cliente HTTP e limpa recursos
func (c *HTTPClient) Close() {
	if transport, ok := c.client.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
}

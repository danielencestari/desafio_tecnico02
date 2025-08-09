package report

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/danielencestari/desafio_tecnico02/pkg/models"
)

// Generator gera relatórios de teste de carga
type Generator struct{}

// NewGenerator cria uma nova instância do gerador de relatórios
func NewGenerator() *Generator {
	return &Generator{}
}

// SaveToFile salva o relatório em arquivo JSON com timestamp
func (g *Generator) SaveToFile(result *models.TestResult) (string, error) {
	// Gerar nome do arquivo com timestamp
	timestamp := result.StartTime.Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("load_test_report_%s.json", timestamp)
	
	// Converter para JSON com indentação
	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("erro ao converter relatório para JSON: %w", err)
	}
	
	// Salvar arquivo
	err = os.WriteFile(filename, jsonData, 0644)
	if err != nil {
		return "", fmt.Errorf("erro ao salvar arquivo %s: %w", filename, err)
	}
	
	return filename, nil
}

// PrintSummary imprime um resumo do relatório no console
func (g *Generator) PrintSummary(result *models.TestResult) {
	fmt.Printf("📊 RELATÓRIO DE TESTE DE CARGA\n")
	fmt.Printf("================================\n\n")
	
	// Informações básicas
	fmt.Printf("🎯 Configuração do Teste:\n")
	fmt.Printf("   URL: %s\n", result.Config.URL)
	fmt.Printf("   Total de Requests: %d\n", result.Config.Requests)
	fmt.Printf("   Concorrência: %d\n", result.Config.Concurrency)
	fmt.Printf("   Duração Total: %v\n\n", result.TotalDuration.Round(time.Millisecond))
	
	// Resultados gerais
	fmt.Printf("📈 Resultados Gerais:\n")
	fmt.Printf("   Requests Executados: %d\n", result.TotalRequests)
	fmt.Printf("   Requests Bem-sucedidos: %d (%.1f%%)\n", 
		result.SuccessfulReqs, 
		float64(result.SuccessfulReqs)/float64(result.TotalRequests)*100)
	fmt.Printf("   Requests Falharam: %d (%.1f%%)\n", 
		result.FailedReqs, 
		float64(result.FailedReqs)/float64(result.TotalRequests)*100)
	fmt.Printf("   Requests por Segundo: %.2f\n\n", result.Statistics.RequestsPerSecond)
	
	// Distribuição de status codes
	fmt.Printf("📋 Distribuição de Status Codes:\n")
	g.printStatusCodeDistribution(result.StatusCodeDist, result.TotalRequests)
	
	// Estatísticas de tempo de resposta
	fmt.Printf("⏱️  Estatísticas de Tempo de Resposta:\n")
	fmt.Printf("   Média: %v\n", result.Statistics.AverageResponseTime.Round(time.Millisecond))
	fmt.Printf("   Mínimo: %v\n", result.Statistics.MinResponseTime.Round(time.Millisecond))
	fmt.Printf("   Máximo: %v\n", result.Statistics.MaxResponseTime.Round(time.Millisecond))
	fmt.Printf("   P50 (Mediana): %v\n", result.Statistics.Percentiles.P50.Round(time.Millisecond))
	fmt.Printf("   P95: %v\n", result.Statistics.Percentiles.P95.Round(time.Millisecond))
	fmt.Printf("   P99: %v\n\n", result.Statistics.Percentiles.P99.Round(time.Millisecond))
}

// printStatusCodeDistribution imprime a distribuição de status codes formatada
func (g *Generator) printStatusCodeDistribution(statusDist map[int]int, totalRequests int) {
	// Ordenar status codes
	statusCodes := make([]int, 0, len(statusDist))
	for code := range statusDist {
		statusCodes = append(statusCodes, code)
	}
	sort.Ints(statusCodes)
	
	// Imprimir cada status code com descrição
	for _, code := range statusCodes {
		count := statusDist[code]
		percentage := float64(count) / float64(totalRequests) * 100
		description := g.getStatusCodeDescription(code)
		
		fmt.Printf("   %d %s: %d (%.1f%%)\n", code, description, count, percentage)
	}
	fmt.Println()
}

// getStatusCodeDescription retorna a descrição de um status code HTTP
func (g *Generator) getStatusCodeDescription(code int) string {
	descriptions := map[int]string{
		200: "OK",
		201: "Created",
		204: "No Content",
		301: "Moved Permanently",
		302: "Found",
		304: "Not Modified",
		400: "Bad Request",
		401: "Unauthorized",
		403: "Forbidden",
		404: "Not Found",
		405: "Method Not Allowed",
		429: "Too Many Requests",
		500: "Internal Server Error",
		502: "Bad Gateway",
		503: "Service Unavailable",
		504: "Gateway Timeout",
	}
	
	if desc, exists := descriptions[code]; exists {
		return desc
	}
	
	// Classificar por categoria se não encontrar descrição específica
	switch {
	case code >= 200 && code < 300:
		return "Success"
	case code >= 300 && code < 400:
		return "Redirection"
	case code >= 400 && code < 500:
		return "Client Error"
	case code >= 500 && code < 600:
		return "Server Error"
	default:
		return "Unknown"
	}
}

// GenerateAndSave gera o relatório, salva em arquivo e imprime resumo
func (g *Generator) GenerateAndSave(result *models.TestResult) (string, error) {
	// Salvar em arquivo
	filename, err := g.SaveToFile(result)
	if err != nil {
		return "", err
	}
	
	// Imprimir resumo no console
	g.PrintSummary(result)
	
	fmt.Printf("💾 Relatório completo salvo em: %s\n", filename)
	
	return filename, nil
}

package unit

import (
	"testing"
	"time"

	"github.com/danielencestari/desafio_tecnico02/internal/metrics"
	"github.com/danielencestari/desafio_tecnico02/pkg/models"
)

func TestCollector_AddResult(t *testing.T) {
	collector := metrics.NewCollector()
	
	result := &models.RequestResult{
		StatusCode:   200,
		ResponseTime: 100 * time.Millisecond,
		Success:      true,
	}
	
	collector.AddResult(result)
	
	if collector.GetTotalResults() != 1 {
		t.Errorf("Esperava 1 resultado, obteve %d", collector.GetTotalResults())
	}
}

func TestCollector_GenerateReport(t *testing.T) {
	collector := metrics.NewCollector()
	
	// Adicionar alguns resultados de teste
	results := []*models.RequestResult{
		{StatusCode: 200, ResponseTime: 100 * time.Millisecond, Success: true},
		{StatusCode: 200, ResponseTime: 200 * time.Millisecond, Success: true},
		{StatusCode: 404, ResponseTime: 50 * time.Millisecond, Success: false},
		{StatusCode: 500, ResponseTime: 300 * time.Millisecond, Success: false},
	}
	
	for _, result := range results {
		collector.AddResult(result)
	}
	
	collector.SetEndTime()
	
	config := &models.Config{
		URL:         "http://example.com",
		Requests:    4,
		Concurrency: 2,
	}
	
	report := collector.GenerateReport(config)
	
	// Verificar totais
	if report.TotalRequests != 4 {
		t.Errorf("Esperava 4 requests totais, obteve %d", report.TotalRequests)
	}
	
	if report.SuccessfulReqs != 2 {
		t.Errorf("Esperava 2 requests bem-sucedidos, obteve %d", report.SuccessfulReqs)
	}
	
	if report.FailedReqs != 2 {
		t.Errorf("Esperava 2 requests falharam, obteve %d", report.FailedReqs)
	}
	
	// Verificar distribuição de status codes
	if report.StatusCodeDist[200] != 2 {
		t.Errorf("Esperava 2 status 200, obteve %d", report.StatusCodeDist[200])
	}
	
	if report.StatusCodeDist[404] != 1 {
		t.Errorf("Esperava 1 status 404, obteve %d", report.StatusCodeDist[404])
	}
	
	if report.StatusCodeDist[500] != 1 {
		t.Errorf("Esperava 1 status 500, obteve %d", report.StatusCodeDist[500])
	}
	
	// Verificar estatísticas básicas
	expectedAvg := 162500000 * time.Nanosecond // (100+200+50+300)/4 = 162.5ms
	if report.Statistics.AverageResponseTime != expectedAvg {
		t.Errorf("Esperava tempo médio %v, obteve %v", expectedAvg, report.Statistics.AverageResponseTime)
	}
	
	if report.Statistics.MinResponseTime != 50*time.Millisecond {
		t.Errorf("Esperava tempo mínimo 50ms, obteve %v", report.Statistics.MinResponseTime)
	}
	
	if report.Statistics.MaxResponseTime != 300*time.Millisecond {
		t.Errorf("Esperava tempo máximo 300ms, obteve %v", report.Statistics.MaxResponseTime)
	}
}

func TestCollector_Percentiles(t *testing.T) {
	collector := metrics.NewCollector()
	
	// Adicionar 100 resultados com tempos conhecidos (1ms, 2ms, 3ms, ..., 100ms)
	for i := 1; i <= 100; i++ {
		result := &models.RequestResult{
			StatusCode:   200,
			ResponseTime: time.Duration(i) * time.Millisecond,
			Success:      true,
		}
		collector.AddResult(result)
	}
	
	collector.SetEndTime()
	
	config := &models.Config{
		URL:         "http://example.com",
		Requests:    100,
		Concurrency: 10,
	}
	
	report := collector.GenerateReport(config)
	
	// Para uma distribuição linear de 1-100ms, verificar se os percentis estão na faixa esperada
	// P50 (mediana) deve estar entre 50-51ms
	// P95 deve estar entre 94-96ms  
	// P99 deve estar entre 98-100ms
	
	p50 := report.Statistics.Percentiles.P50
	if p50 < 50*time.Millisecond || p50 > 51*time.Millisecond {
		t.Errorf("P50 fora da faixa esperada (50-51ms): %v", p50)
	}
	
	p95 := report.Statistics.Percentiles.P95
	if p95 < 94*time.Millisecond || p95 > 96*time.Millisecond {
		t.Errorf("P95 fora da faixa esperada (94-96ms): %v", p95)
	}
	
	p99 := report.Statistics.Percentiles.P99
	if p99 < 98*time.Millisecond || p99 > 100*time.Millisecond {
		t.Errorf("P99 fora da faixa esperada (98-100ms): %v", p99)
	}
}

func TestCollector_ThreadSafety(t *testing.T) {
	collector := metrics.NewCollector()
	
	// Testar thread safety com goroutines concorrentes
	numGoroutines := 10
	resultsPerGoroutine := 100
	
	done := make(chan bool, numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		go func() {
			for j := 0; j < resultsPerGoroutine; j++ {
				result := &models.RequestResult{
					StatusCode:   200,
					ResponseTime: 100 * time.Millisecond,
					Success:      true,
				}
				collector.AddResult(result)
			}
			done <- true
		}()
	}
	
	// Aguardar todas as goroutines terminarem
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
	
	expectedTotal := numGoroutines * resultsPerGoroutine
	if collector.GetTotalResults() != expectedTotal {
		t.Errorf("Esperava %d resultados totais, obteve %d", expectedTotal, collector.GetTotalResults())
	}
}

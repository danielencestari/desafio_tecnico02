package metrics

import (
	"sort"
	"sync"
	"time"

	"github.com/danielencestari/desafio_tecnico02/pkg/models"
)

// Collector coleta e processa métricas de forma thread-safe
type Collector struct {
	mu            sync.RWMutex
	results       []*models.RequestResult
	statusCounts  map[int]int
	startTime     time.Time
	endTime       time.Time
}

// NewCollector cria uma nova instância do coletor de métricas
func NewCollector() *Collector {
	return &Collector{
		results:      make([]*models.RequestResult, 0),
		statusCounts: make(map[int]int),
		startTime:    time.Now(),
	}
}

// AddResult adiciona um resultado de requisição às métricas
func (c *Collector) AddResult(result *models.RequestResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.results = append(c.results, result)
	c.statusCounts[result.StatusCode]++
}

// SetEndTime marca o fim da coleta
func (c *Collector) SetEndTime() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.endTime = time.Now()
}

// GenerateReport gera o relatório final com todas as estatísticas
func (c *Collector) GenerateReport(config *models.Config) *models.TestResult {
	c.mu.RLock()
	defer c.mu.RUnlock()

	totalRequests := len(c.results)
	successfulReqs := 0
	failedReqs := 0
	responseTimes := make([]time.Duration, 0, totalRequests)

	// Processar resultados
	for _, result := range c.results {
		if result.Success {
			successfulReqs++
		} else {
			failedReqs++
		}
		responseTimes = append(responseTimes, result.ResponseTime)
	}

	// Calcular estatísticas
	statistics := c.calculateStatistics(responseTimes)

	return &models.TestResult{
		Config:           *config,
		StartTime:        c.startTime,
		EndTime:          c.endTime,
		TotalDuration:    c.endTime.Sub(c.startTime),
		TotalRequests:    totalRequests,
		SuccessfulReqs:   successfulReqs,
		FailedReqs:       failedReqs,
		StatusCodeDist:   c.copyStatusCounts(),
		ResponseTimes:    responseTimes,
		Statistics:       statistics,
	}
}

// calculateStatistics calcula as estatísticas dos tempos de resposta
func (c *Collector) calculateStatistics(responseTimes []time.Duration) models.Statistics {
	if len(responseTimes) == 0 {
		return models.Statistics{}
	}

	// Ordenar tempos para cálculo de percentis
	sortedTimes := make([]time.Duration, len(responseTimes))
	copy(sortedTimes, responseTimes)
	sort.Slice(sortedTimes, func(i, j int) bool {
		return sortedTimes[i] < sortedTimes[j]
	})

	// Calcular estatísticas básicas
	var totalTime time.Duration
	minTime := sortedTimes[0]
	maxTime := sortedTimes[len(sortedTimes)-1]

	for _, t := range responseTimes {
		totalTime += t
	}

	avgTime := totalTime / time.Duration(len(responseTimes))
	
	// Calcular requests por segundo
	totalDuration := c.endTime.Sub(c.startTime)
	requestsPerSecond := float64(len(responseTimes)) / totalDuration.Seconds()

	// Calcular percentis
	percentiles := c.calculatePercentiles(sortedTimes)

	return models.Statistics{
		AverageResponseTime: avgTime,
		MinResponseTime:     minTime,
		MaxResponseTime:     maxTime,
		RequestsPerSecond:   requestsPerSecond,
		Percentiles:         percentiles,
	}
}

// calculatePercentiles calcula os percentis P50, P95 e P99
func (c *Collector) calculatePercentiles(sortedTimes []time.Duration) models.Percentiles {
	if len(sortedTimes) == 0 {
		return models.Percentiles{}
	}

	return models.Percentiles{
		P50: c.getPercentile(sortedTimes, 50),
		P95: c.getPercentile(sortedTimes, 95),
		P99: c.getPercentile(sortedTimes, 99),
	}
}

// getPercentile calcula um percentil específico
func (c *Collector) getPercentile(sortedTimes []time.Duration, percentile int) time.Duration {
	if len(sortedTimes) == 0 {
		return 0
	}

	// Calcular índice do percentil
	index := float64(percentile) / 100.0 * float64(len(sortedTimes)-1)
	
	// Se o índice for exato, retornar o valor
	if index == float64(int(index)) {
		return sortedTimes[int(index)]
	}

	// Interpolar entre dois valores
	lowerIndex := int(index)
	upperIndex := lowerIndex + 1
	
	if upperIndex >= len(sortedTimes) {
		return sortedTimes[len(sortedTimes)-1]
	}

	// Interpolação linear
	weight := index - float64(lowerIndex)
	lowerValue := float64(sortedTimes[lowerIndex])
	upperValue := float64(sortedTimes[upperIndex])
	
	interpolated := lowerValue + weight*(upperValue-lowerValue)
	return time.Duration(interpolated)
}

// copyStatusCounts cria uma cópia do mapa de status codes
func (c *Collector) copyStatusCounts() map[int]int {
	copy := make(map[int]int)
	for k, v := range c.statusCounts {
		copy[k] = v
	}
	return copy
}

// GetTotalResults retorna o número total de resultados coletados
func (c *Collector) GetTotalResults() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.results)
}

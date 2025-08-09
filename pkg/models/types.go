package models

import "time"

// Config representa a configuração do teste de carga
type Config struct {
	URL         string `json:"url"`
	Requests    int    `json:"requests"`
	Concurrency int    `json:"concurrency"`
}

// RequestResult representa o resultado de uma única requisição
type RequestResult struct {
	StatusCode   int           `json:"status_code"`
	ResponseTime time.Duration `json:"response_time_ms"`
	Error        string        `json:"error,omitempty"`
	Success      bool          `json:"success"`
}

// TestResult representa o resultado completo do teste de carga
type TestResult struct {
	Config           Config                   `json:"config"`
	StartTime        time.Time               `json:"start_time"`
	EndTime          time.Time               `json:"end_time"`
	TotalDuration    time.Duration           `json:"total_duration_ms"`
	TotalRequests    int                     `json:"total_requests"`
	SuccessfulReqs   int                     `json:"successful_requests"`
	FailedReqs       int                     `json:"failed_requests"`
	StatusCodeDist   map[int]int             `json:"status_code_distribution"`
	ResponseTimes    []time.Duration         `json:"response_times_ms"`
	Statistics       Statistics              `json:"statistics"`
}

// Statistics representa as estatísticas calculadas
type Statistics struct {
	AverageResponseTime time.Duration `json:"average_response_time_ms"`
	MinResponseTime     time.Duration `json:"min_response_time_ms"`
	MaxResponseTime     time.Duration `json:"max_response_time_ms"`
	RequestsPerSecond   float64       `json:"requests_per_second"`
	Percentiles         Percentiles   `json:"percentiles"`
}

// Percentiles representa os percentis calculados
type Percentiles struct {
	P50 time.Duration `json:"p50_ms"`
	P95 time.Duration `json:"p95_ms"`
	P99 time.Duration `json:"p99_ms"`
}

package tester

import (
	"context"
	"fmt"
	"sync"

	"github.com/danielencestari/desafio_tecnico02/internal/client"
	"github.com/danielencestari/desafio_tecnico02/internal/metrics"
	"github.com/danielencestari/desafio_tecnico02/pkg/models"
)

// LoadTester representa o engine de teste de carga
type LoadTester struct {
	config    *models.Config
	client    *client.HTTPClient
	collector *metrics.Collector
}

// NewLoadTester cria uma nova instância do load tester
func NewLoadTester(config *models.Config) *LoadTester {
	return &LoadTester{
		config:    config,
		client:    client.NewHTTPClient(config.URL),
		collector: metrics.NewCollector(),
	}
}

// Run executa o teste de carga e retorna o resultado
func (lt *LoadTester) Run(ctx context.Context) (*models.TestResult, error) {
	fmt.Printf("🚀 Iniciando teste de carga...\n")
	fmt.Printf("📍 URL: %s\n", lt.config.URL)
	fmt.Printf("📊 Requests: %d\n", lt.config.Requests)
	fmt.Printf("⚡ Concorrência: %d\n", lt.config.Concurrency)
	fmt.Printf("⏱️  Timeout por request: 30s\n\n")

	// Criar channels para comunicação
	jobs := make(chan int, lt.config.Requests)
	results := make(chan *models.RequestResult, lt.config.Requests)
	
	// WaitGroup para aguardar todos os workers
	var wg sync.WaitGroup
	
	// Context com cancelamento para emergências
	testCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	
	// Iniciar workers (goroutines)
	for w := 0; w < lt.config.Concurrency; w++ {
		wg.Add(1)
		go lt.worker(testCtx, w, jobs, results, &wg)
	}
	
	// Goroutine para coletar resultados
	go lt.resultCollector(results)
	
	// Enviar jobs para os workers
	go func() {
		defer close(jobs)
		for i := 0; i < lt.config.Requests; i++ {
			select {
			case jobs <- i:
				// Job enviado com sucesso
			case <-testCtx.Done():
				// Context cancelado, parar de enviar jobs
				return
			}
		}
	}()
	
	// Aguardar todos os workers terminarem
	wg.Wait()
	close(results)
	
	// Marcar fim da coleta
	lt.collector.SetEndTime()
	
	// Fechar cliente HTTP
	lt.client.Close()
	
	fmt.Printf("✅ Teste concluído!\n\n")
	
	// Gerar e retornar relatório
	report := lt.collector.GenerateReport(lt.config)
	return report, nil
}

// worker executa requests HTTP em uma goroutine
func (lt *LoadTester) worker(ctx context.Context, workerID int, jobs <-chan int, results chan<- *models.RequestResult, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for {
		select {
		case jobID, ok := <-jobs:
			if !ok {
				// Canal de jobs fechado, worker termina
				return
			}
			
			// Executar request
			result := lt.client.MakeRequest(ctx)
			
			// Enviar resultado
			select {
			case results <- result:
				// Resultado enviado com sucesso
			case <-ctx.Done():
				// Context cancelado
				return
			}
			
			// Log de progresso a cada 100 requests (apenas worker 0)
			if workerID == 0 && (jobID+1)%100 == 0 {
				fmt.Printf("📈 Progresso: %d/%d requests executados\n", jobID+1, lt.config.Requests)
			}
			
		case <-ctx.Done():
			// Context cancelado, worker termina
			return
		}
	}
}

// resultCollector coleta os resultados dos workers
func (lt *LoadTester) resultCollector(results <-chan *models.RequestResult) {
	for result := range results {
		lt.collector.AddResult(result)
	}
}

// GetProgress retorna o progresso atual do teste
func (lt *LoadTester) GetProgress() (int, int) {
	completed := lt.collector.GetTotalResults()
	total := lt.config.Requests
	return completed, total
}

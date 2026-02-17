package main

import (
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"sync"
	"time"
)

type result struct {
	statusCode int
	err        error
}

func main() {
	targetURL := flag.String("url", "", "URL do serviço a ser testado")
	totalRequests := flag.Int("requests", 0, "Número total de requests")
	concurrency := flag.Int("concurrency", 0, "Número de chamadas simultâneas")
	flag.Parse()

	if err := validateInput(*targetURL, *totalRequests, *concurrency); err != nil {
		fmt.Printf("Erro: %v\n\n", err)
		flag.Usage()
		os.Exit(1)
	}

	start := time.Now()
	statusCodes, success200, requestErrors := runLoadTest(*targetURL, *totalRequests, *concurrency)
	totalDuration := time.Since(start)

	printReport(totalDuration, *totalRequests, success200, requestErrors, statusCodes)
}

func validateInput(rawURL string, requests, concurrency int) error {
	if rawURL == "" {
		return fmt.Errorf("o parâmetro --url é obrigatório")
	}

	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("URL inválida: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("a URL deve começar com http:// ou https://")
	}

	if requests <= 0 {
		return fmt.Errorf("o parâmetro --requests deve ser maior que 0")
	}

	if concurrency <= 0 {
		return fmt.Errorf("o parâmetro --concurrency deve ser maior que 0")
	}

	if concurrency > requests {
		return fmt.Errorf("--concurrency não pode ser maior que --requests")
	}

	return nil
}

func runLoadTest(targetURL string, totalRequests, concurrency int) (map[int]int, int, int) {
	jobs := make(chan struct{})
	results := make(chan result, totalRequests)

	var wg sync.WaitGroup

	client := &http.Client{Timeout: 30 * time.Second}

	for range concurrency {
		wg.Add(1)
		go worker(client, targetURL, jobs, results, &wg)
	}

	go func() {
		for range totalRequests {
			jobs <- struct{}{}
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	statusCodes := make(map[int]int)
	success200 := 0
	requestErrors := 0

	for res := range results {
		if res.err != nil {
			requestErrors++
			continue
		}

		statusCodes[res.statusCode]++
		if res.statusCode == http.StatusOK {
			success200++
		}
	}

	return statusCodes, success200, requestErrors
}

func worker(client *http.Client, targetURL string, jobs <-chan struct{}, results chan<- result, wg *sync.WaitGroup) {
	defer wg.Done()

	for range jobs {
		resp, err := client.Get(targetURL)
		if err != nil {
			results <- result{err: err}
			continue
		}

		_ = resp.Body.Close()
		results <- result{statusCode: resp.StatusCode}
	}
}

func printReport(totalDuration time.Duration, totalRequests, success200, requestErrors int, statusCodes map[int]int) {
	fmt.Println("\n===== Relatório de Teste de Carga =====")
	fmt.Printf("Tempo total: %s\n", totalDuration)
	fmt.Printf("Total de requests: %d\n", totalRequests)
	fmt.Printf("Requests com status 200: %d\n", success200)
	fmt.Printf("Erros de request: %d\n", requestErrors)

	fmt.Println("Distribuição de status HTTP:")
	if len(statusCodes) == 0 {
		fmt.Println("  Nenhum status HTTP recebido")
		return
	}

	keys := make([]int, 0, len(statusCodes))
	for code := range statusCodes {
		keys = append(keys, code)
	}
	sort.Ints(keys)

	for _, code := range keys {
		fmt.Printf("  %d: %d\n", code, statusCodes[code])
	}
}
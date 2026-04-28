package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	url := flag.String("url", "", "URL do serviço")
	total := flag.Int("requests", 0, "Número total de requisições")
	workers := flag.Int("concurrency", 0, "Chamadas simultâneas")
	flag.Parse()

	if *url == "" || *total <= 0 || *workers <= 0 {
		fmt.Fprintln(os.Stderr, "uso: stresscli --url=<URL> --requests=<N> --concurrency=<N>")
		flag.PrintDefaults()
		os.Exit(2)
	}

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	var idx atomic.Int64
	var wg sync.WaitGroup
	statusMu := sync.Mutex{}
	statusCounts := make(map[int]int64)
	start := time.Now()

	for w := 0; w < *workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				n := idx.Add(1)
				if n > int64(*total) {
					return
				}

				req, err := http.NewRequest(http.MethodGet, *url, nil)
				if err != nil {
					recordStatus(&statusMu, statusCounts, 0)
					continue
				}

				resp, err := client.Do(req)
				if err != nil {
					recordStatus(&statusMu, statusCounts, 0)
					continue
				}

				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()

				recordStatus(&statusMu, statusCounts, resp.StatusCode)
			}
		}()
	}

	wg.Wait()
	elapsed := time.Since(start)

	printReport(elapsed, statusCounts)
}

func recordStatus(mu *sync.Mutex, m map[int]int64, code int) {
	mu.Lock()
	m[code]++
	mu.Unlock()
}

func printReport(elapsed time.Duration, counts map[int]int64) {
	var sum int64
	for _, c := range counts {
		sum += c
	}

	ok := counts[200]
	var others []int
	for code := range counts {
		if code != 200 {
			others = append(others, code)
		}
	}
	sort.Ints(others)

	fmt.Println()
	fmt.Printf("Tempo total: %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Requisições realizadas: %d\n", sum)
	fmt.Printf("HTTP 200: %d\n", ok)

	if len(others) > 0 {
		fmt.Println("Outros códigos de status:")
		for _, code := range others {
			label := fmt.Sprintf("%d", code)
			if code == 0 {
				label = "falha de rede / timeout / sem resposta"
			}
			fmt.Printf("  %s: %d\n", label, counts[code])
		}
	}
}

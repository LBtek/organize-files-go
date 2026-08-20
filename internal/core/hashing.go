package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sync"
)

const hashChunkSize = 1024 * 1024 // 1 MiB por leitura

// hashFile calcula o SHA-256 de um arquivo lendo em blocos (streaming, sem
// carregar o conteúdo em memória).
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	buf := make([]byte, hashChunkSize)
	for {
		n, rerr := f.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", rerr
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashFiles calcula hashes em paralelo com um pool de workers. A leitura de
// disco libera a CPU, então goroutines aumentam muito a vazão. Arquivos que
// sumiram ou ficaram ilegíveis são ignorados (nunca abortam a análise).
func hashFiles(ctx context.Context, paths []string, workers int, progress ProgressFunc) map[string]string {
	results := make(map[string]string, len(paths))
	if len(paths) == 0 {
		return results
	}
	if workers <= 0 {
		workers = 8
	}

	jobs := make(chan string)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// produtor: alimenta os workers, respeitando o cancelamento
	go func() {
		defer close(jobs)
		for _, p := range paths {
			select {
			case jobs <- p:
			case <-ctx.Done():
				return
			}
		}
	}()

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				if ctx.Err() != nil {
					return
				}
				digest, err := hashFile(p)
				if err != nil {
					continue
				}
				mu.Lock()
				results[p] = digest
				done := len(results)
				mu.Unlock()
				if progress != nil && (done%50 == 0 || done == len(paths)) {
					progress(done, len(paths), fmt.Sprintf("Comparando conteúdo: %d/%d arquivos", done, len(paths)))
				}
			}
		}()
	}
	wg.Wait()
	return results
}

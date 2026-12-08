package crawler

import (
	"asp-go/internal/config"
	"asp-go/internal/detector"
	"asp-go/internal/fetcher"
	"asp-go/internal/logger"
	"asp-go/internal/storage"
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Procesa un batch de numWorkers urls:
func worker(ctx context.Context, timeout time.Duration, id int, jobs <-chan config.Site, results chan<- storage.Scan, summary *Summary, limiter *Limiter, logHandler *logger.Logger) {
	for site := range jobs {
		if ctx.Err() != nil {
			break
		}

		// Parsea la URL y revisa si su host es válido:
		parsedURL, err := url.Parse(site.URL)
		if err != nil {
			logHandler.Error(err)
			summary.IncrementFailures()
			continue
		}
		host := strings.ToLower(parsedURL.Hostname())

		if host == "" {
			logHandler.Error(fmt.Errorf("invalid host entry: %s", site.URL))
			summary.IncrementFailures()
			continue
		}

		waitErr := limiter.Wait(ctx, host)

		startReq := time.Now()

		if waitErr != nil {
			if errors.Is(waitErr, context.Canceled) || errors.Is(waitErr, context.DeadlineExceeded) {
				return
			}

			logHandler.Error(waitErr)
			summary.IncrementFailures()
			continue
		}

		ctxTimeout, cancel := context.WithTimeout(ctx, timeout)

		r, err := fetcher.Fetch(ctxTimeout, site.URL)
		cancel()

		duration := time.Since(startReq)

		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}

			scan := storage.Scan{
				StatusCode: nil,
				Detections: nil,
				HostName:   host,
			}

			results <- scan

			logHandler.Error(err)
			summary.IncrementFailures()
			continue
		}

		res := detector.Detect(r)

		scan := storage.Scan{
			StatusCode: &r.StatusCode,
			Title:      &res.Title,
			Detections: res.Detections,
			HostName:   host,
		}

		results <- scan

		// Imprime resultados en la consola:
		msg := fmt.Sprintf("%d %s", id, res)
		logHandler.SuccessTime(msg, duration)

		summary.IncrementSuccess()
	}
}

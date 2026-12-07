// Package middleware bundles basic utilities and defaults for the Café REST APIs
package middleware

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/LucasSim0n/cafe/internal/httpx"
	"github.com/LucasSim0n/cafe/internal/routing"
)

type LoggerConfig struct {
	Output io.Writer
}

var DefaultLogger = LoggerConfig{
	Output: os.Stdout,
}

func Logger(cfg LoggerConfig) routing.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			rw := httpx.NewResponseWriter(w)

			start := time.Now()

			next(rw, r)

			if _, err := fmt.Fprintf(cfg.Output,
				"%s %s %d %s\n",
				r.Method,
				r.URL.Path,
				rw.Status,
				time.Since(start),
			); err != nil {
				log.Println(err)
			}
		}
	}
}

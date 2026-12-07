package middleware

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime/debug"

	"github.com/LucasSim0n/cafe/internal/httpx"
	"github.com/LucasSim0n/cafe/internal/routing"
)

type RecoveryConfig struct {
	WithStack bool
	Output    io.Writer
}

func DefaultRecovery(withStack bool) RecoveryConfig {
	return RecoveryConfig{
		WithStack: withStack,
		Output:    os.Stdout,
	}
}

func Recovery(cfg RecoveryConfig) routing.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			rw := httpx.NewResponseWriter(w)

			defer func() {
				if rec := recover(); rec != nil {
					msg := fmt.Sprintf("panic recovered: %v", rec)

					if cfg.WithStack {
						msg = fmt.Sprintf("%s\n%s", msg, debug.Stack())
					}

					if _, err := fmt.Fprint(cfg.Output, msg); err != nil {
						log.Println(err)
					}
				}

				if !rw.ResponseStarted {
					http.Error(rw, "Internal Server Error", http.StatusInternalServerError)
				}
			}()

			next(rw, r)
		}
	}
}

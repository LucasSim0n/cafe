package cafe

import (
	"net/http"

	"github.com/LucasSim0n/cafe/internal/middleware"
	"github.com/LucasSim0n/cafe/internal/routing"
)

type (
	App            = routing.App
	Router         = routing.Router
	Route          = routing.Route
	Middleware     = routing.Middleware
	HandlerFunc    = http.HandlerFunc
	LoggerConfig   = middleware.LoggerConfig
	RecoveryConfig = middleware.RecoveryConfig
)

func NewServer() *App {
	a := routing.NewServer()
	return a
}

func NewRouter(prefix string) *Router {
	r := routing.NewRouter(prefix)
	return r
}

func Logger(cfg LoggerConfig) Middleware {
	return middleware.Logger(cfg)
}

func DefaultLogger() Middleware {
	return middleware.Logger(middleware.DefaultLogger)
}

func Recovery(cfg RecoveryConfig) Middleware {
	return middleware.Recovery(cfg)
}

func DefaultRecovery(withStack bool) Middleware {
	return middleware.Recovery(middleware.DefaultRecovery(withStack))
}

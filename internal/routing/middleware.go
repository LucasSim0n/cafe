package routing

import (
	"net/http"
	"slices"
)

type Middleware func(next http.HandlerFunc) http.HandlerFunc

func chain(f http.HandlerFunc, mws []Middleware) http.HandlerFunc {
	if len(mws) == 0 {
		return f
	}

	for _, mw := range slices.Backward(mws) {
		f = mw(f)
	}

	return f
}

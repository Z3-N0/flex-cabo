package web

import (
	"net/http"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/web/middleware"
)

// New builds the app's HTTP handler. It returns an error because later steps
func New(logger *flexlog.Logger) (http.Handler, error) {
	mux := http.NewServeMux()
	registerRoutes(mux)

	return middleware.Chain(mux,
		middleware.RequestID,
		middleware.Logging(logger),
		middleware.Recover(logger),
		middleware.SecurityHeaders,
	), nil
}

package middleware

import (
	"log"
	"net/http"
	"time"
)

func LoggingMiddleWare(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Log request received
		// logger.Info("Incoming request",
		// 	zap.String("method", r.Method),
		// 	zap.String("path", r.URL.Path),
		// 	zap.String("remote_addr", r.RemoteAddr),
		// )
		log.Printf("Request : %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		// Log request completed
		// logger.Info("Request completed",
		// 	zap.String("method", r.Method),
		// 	zap.String("path", r.URL.Path),
		// 	zap.Duration("duration", time.Since(start)),
		// )
		log.Printf("Completed in %v", time.Since(start))
	})
}

// func LoggingMiddleWare(logger *zap.Logger) func(http.Handler) http.Handler {
// 	return func(next http.Handler) http.Handler {
// 		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 			start := time.Now()

// 			// Log request received
// 			logger.Info("Incoming request",
// 				zap.String("method", r.Method),
// 				zap.String("path", r.URL.Path),
// 				zap.String("remote_addr", r.RemoteAddr),
// 			)

// 			next.ServeHTTP(w, r)

// 			// Log request completed
// 			logger.Info("Request completed",
// 				zap.String("method", r.Method),
// 				zap.String("path", r.URL.Path),
// 				zap.Duration("duration", time.Since(start)),
// 			)
// 		})
// 	}
// }

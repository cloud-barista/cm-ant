package app

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	_ "github.com/cloud-barista/cm-ant/api"
	"github.com/cloud-barista/cm-ant/internal/config"

	"github.com/labstack/echo/v4/middleware"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
)

var (
	logSkipPattern = [][]string{
		{"/ant/swagger/*"},
		{"/ant/readyz"},
	}
)

func setMiddleware(e *echo.Echo) {
	e.Use(
		middleware.Secure(),
		middleware.RequestID(),
		middleware.Recover(),
		middleware.Gzip(),
		middleware.CORS(),
		Zerologger(logSkipPattern),
		middleware.TimeoutWithConfig(
			middleware.TimeoutConfig{
				Skipper:      middleware.DefaultSkipper,
				ErrorMessage: "request timeout",
				OnTimeoutRouteErrorHandler: func(err error, c echo.Context) {
					log.Info().Msg(c.Path())
				},
				Timeout: 3000 * time.Second,
			},
		),

		middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(20)),
	)

	if config.AppConfig.API.Auth.Enabled {
		e.Use(middleware.BasicAuthWithConfig(middleware.BasicAuthConfig{
			Skipper: basicAuthSkipper,
			Validator: func(username, password string, c echo.Context) (bool, error) {
				userOK := subtle.ConstantTimeCompare([]byte(username), []byte(config.AppConfig.API.Auth.Username)) == 1
				passOK := subtle.ConstantTimeCompare([]byte(password), []byte(config.AppConfig.API.Auth.Password)) == 1
				return userOK && passOK, nil
			},
		}))
	}
}

func basicAuthSkipper(c echo.Context) bool {
	path := c.Request().URL.Path
	return path == "/ant/readyz" || strings.HasPrefix(path, "/ant/swagger/")
}

func Zerologger(skipPatterns [][]string) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		Skipper: func(c echo.Context) bool {
			path := c.Request().URL.Path
			query := c.Request().URL.RawQuery
			for _, patterns := range skipPatterns {
				isAllMatched := true
				for _, pattern := range patterns {
					if !strings.Contains(path+query, pattern) {
						isAllMatched = false
						break
					}
				}
				if isAllMatched {
					return true
				}
			}
			return false
		},
		LogError:         true,
		LogRequestID:     true,
		LogRemoteIP:      true,
		LogHost:          true,
		LogMethod:        true,
		LogURI:           true,
		LogUserAgent:     false,
		LogStatus:        true,
		LogLatency:       true,
		LogContentLength: true,
		LogResponseSize:  true,
		// HandleError:      true, // forwards error to the global error handler, so it can decide appropriate status code
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error == nil {
				if v.Method != http.MethodOptions {
					log.Info().
						Str("ID", v.RequestID).
						Str("Method", v.Method).
						Str("URI", v.URI).
						Str("clientIP", v.RemoteIP).
						//Str("host", v.Host).
						//Str("user_agent", v.UserAgent).
						Int("status", v.Status).
						//Int64("latency", v.Latency.Nanoseconds()).
						Str("latency", v.Latency.String()).
						//Str("bytes_in", v.ContentLength).
						//Int64("bytes_out", v.ResponseSize).
						Msg("")
				}
			} else {
				log.Error().
					Err(v.Error).
					Str("ID", v.RequestID).
					Str("Method", v.Method).
					Str("URI", v.URI).
					Str("clientIP", v.RemoteIP).
					// Str("host", v.Host).
					//Str("user_agent", v.UserAgent).
					Int("status", v.Status).
					// Int64("latency", v.Latency.Nanoseconds()).
					Str("latency", v.Latency.String()).
					//Str("bytes_in", v.ContentLength).
					//Int64("bytes_out", v.ResponseSize).
					Msg("")
			}
			return nil
		},
	})
}

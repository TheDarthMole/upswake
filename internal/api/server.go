package api

import (
	"context"
	"log/slog"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/spf13/afero"

	_ "github.com/TheDarthMole/upswake/internal/api/docs" // swaggo docs
	"github.com/TheDarthMole/upswake/internal/logging"
)

type Server struct {
	ctx    context.Context
	cancel context.CancelFunc
	echo   *echo.Echo
	logger *slog.Logger
}

type CustomValidator struct {
	validator *validator.Validate
	ctx       context.Context
}

func NewCustomValidator(ctx context.Context) *CustomValidator {
	return &CustomValidator{
		validator: validator.New(),
		ctx:       ctx,
	}
}

func (cv *CustomValidator) Validate(i any) error {
	return cv.validator.StructCtx(cv.ctx, i)
}

func NewServer(ctx context.Context, logger *slog.Logger) *Server {
	newCtx, cancel := context.WithCancel(ctx)
	app := echo.New()
	app.Logger = logger

	app.Validator = NewCustomValidator(newCtx)
	app.Pre(middleware.RemoveTrailingSlash())
	app.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus: true,
		LogURI:    true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			slogAttrs := []slog.Attr{
				slog.String("remote_ip", logging.SanitizeString(c.RealIP())),
				slog.String("host", logging.SanitizeString(c.Request().Host)),
				slog.String("method", c.Request().Method),
				slog.String("uri", logging.SanitizeString(v.URI)),
				slog.String("user_agent", logging.SanitizeString(c.Request().UserAgent())),
				slog.Int("status", v.Status),
			}

			if additionalValues := c.Get("request_logger_values"); additionalValues != nil {
				if attrs, ok := additionalValues.([]slog.Attr); ok {
					slogAttrs = append(slogAttrs, attrs...)
				}
			}

			if v.Error != nil {
				slogAttrs = append(slogAttrs, slog.String("error", v.Error.Error()))
				c.Logger().LogAttrs(
					context.Background(), slog.LevelError, "REQUEST_ERROR",
					slogAttrs...,
				)
				return nil
			}
			c.Logger().LogAttrs(
				context.Background(), slog.LevelInfo, "REQUEST",
				slogAttrs...,
			)
			return nil
		},
	}))

	return &Server{
		ctx:    newCtx,
		cancel: cancel,
		echo:   app,
		logger: logger,
	}
}

func (s *Server) Start(fs afero.Fs, address string, useSSL bool, certFile, keyFile string) error {
	ioFS := afero.NewIOFS(fs)
	start := echo.StartConfig{
		Address:         address,
		HideBanner:      true,
		HidePort:        false,
		CertFilesystem:  ioFS,
		GracefulTimeout: 5 * time.Second,
	}
	if useSSL {
		s.echo.Pre(middleware.HTTPSRedirect())
		return start.StartTLS(s.ctx, s.echo, certFile, keyFile)
	}

	return start.Start(s.ctx, s.echo)
}

func (s *Server) Stop() error {
	s.cancel()
	return nil
}

func (s *Server) Root() *echo.Group {
	return s.echo.Group("")
}

func (s *Server) API() *echo.Group {
	return s.echo.Group("/api")
}

package handlers

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/TheDarthMole/upswake/internal/domain/entity"
	"github.com/TheDarthMole/upswake/internal/logging"
	"github.com/TheDarthMole/upswake/internal/network"
	"github.com/TheDarthMole/upswake/internal/wol"
)

var (
	ErrorBindingRequest       = errors.New("failed to parse request body")
	ErrorValidatingRequest    = errors.New("failed to validate request body")
	ErrorCreatingTargetServer = errors.New("failed to create target server")
	ErrorBroadcastAddress     = errors.New("no broadcast addresses available or invalid broadcast address encountered")
	ErrorSendingWoLPacket     = errors.New("failed to send wake on LAN packet")
)

const (
	BroadcastWoLSentMessage = "Wake on LAN packets sent to all available broadcast addresses"
	WoLSentMessage          = "Wake on LAN packet sent"
)

type ServerHandler struct {
	newTargetServer    func(name, mac, broadcast string, interval time.Duration, port int, rules []string) (*entity.TargetServer, error)
	broadcastAddresses func() ([]net.IP, error)
	logger             *slog.Logger
}

type WakeServerRequest struct {
	Broadcast string `json:"broadcast" validate:"required,ip" example:"192.168.1.13"`
	Mac       string `json:"mac" validate:"required,mac" example:"00:11:22:33:44:55"`
	Port      int    `json:"port" validate:"gte=1,lte=65535" example:"9"`
}

type BroadcastWakeRequest struct {
	Mac  string `json:"mac" validate:"required,mac" example:"00:11:22:33:44:55"`
	Port int    `json:"port" validate:"gte=1,lte=65535" example:"9"`
}

func NewWakeServerRequest() *WakeServerRequest {
	return &WakeServerRequest{
		Port: entity.DefaultWoLPort,
	}
}

func NewBroadcastWakeRequest() *BroadcastWakeRequest {
	return &BroadcastWakeRequest{
		Port: entity.DefaultWoLPort,
	}
}

func NewServerHandler(logger *slog.Logger) *ServerHandler {
	return &ServerHandler{
		newTargetServer:    entity.NewTargetServer,
		broadcastAddresses: network.GetAllBroadcastAddresses,
		logger:             logger,
	}
}

func (s *ServerHandler) Register(g *echo.Group) {
	g.POST("/wake", s.WakeServer)
	g.POST("/broadcastwake", s.BroadcastWakeServer)
}

// WakeServer godoc
//
//	@Summary		Wake a server using a MAC and a broadcast address
//	@Description	Wake a server using Wake on LAN using the MAC and broadcast address provided
//	@Tags			servers
//	@Accept			json
//	@Produce		json
//	@Param			wakeServerRequest	body		WakeServerRequest	true	"Wake server request"
//	@Success		201					{object}	Response			"Wake on LAN packet sent"
//	@Failure		400					{object}	Response			"Input validation failed"
//	@Failure		500					{object}	Response			"Wake on LAN packet failed to send"
//	@Router			/api/servers/wake [post]
func (s *ServerHandler) WakeServer(c *echo.Context) error {
	wsRequest := NewWakeServerRequest()
	if err := c.Bind(wsRequest); err != nil {
		s.logger.Error("failed to bind wake server request", slog.Any("error", err))
		return c.JSON(http.StatusBadRequest, Response{Message: ErrorBindingRequest.Error()})
	}

	if err := c.Validate(wsRequest); err != nil {
		s.logger.Error("failed to validate wake server request", slog.Any("error", err))
		return c.JSON(http.StatusBadRequest, Response{Message: ErrorValidatingRequest.Error()})
	}

	ts, err := s.newTargetServer(
		"API Request",
		wsRequest.Mac,
		wsRequest.Broadcast,
		15*time.Minute,
		wsRequest.Port,
		[]string{},
	)
	if err != nil {
		s.logger.Error("failed to create target server", slog.Any("error", err))
		return c.JSON(http.StatusInternalServerError, Response{Message: ErrorCreatingTargetServer.Error()})
	}

	wolClient := wol.NewWoLClient(ts)

	if err = wolClient.Wake(); err != nil {
		s.logger.Error("failed to send wake on lan", slog.Any("error", err))
		return c.JSON(http.StatusInternalServerError, Response{Message: ErrorSendingWoLPacket.Error()})
	}

	s.logger.Info("wake on lan packet sent", slog.String("mac", logging.SanitizeString(wsRequest.Mac)))
	return c.JSON(http.StatusCreated, Response{Message: WoLSentMessage})
}

// BroadcastWakeServer godoc
//
//	@Summary		Wake a server using just a MAC
//	@Description	Wake a server using Wake on LAN by using the MAC and enumerating all available broadcast addresses
//	@Tags			servers
//	@Accept			json
//	@Produce		json
//	@Param			broadcastWakeRequest	body		BroadcastWakeRequest	true	"Broadcast wake request"
//	@Success		201						{object}	Response				"Wake on LAN packets successfully sent to all available broadcast addresses"
//	@Failure		400						{object}	Response				"Input validation failed"
//	@Failure		500						{object}	Response				"Wake on LAN packet failed to send"
//	@Router			/api/servers/broadcastwake [post]
func (s *ServerHandler) BroadcastWakeServer(c *echo.Context) error {
	wsRequest := NewBroadcastWakeRequest()
	if err := c.Bind(wsRequest); err != nil {
		s.logger.Error("failed to bind wake server request", slog.Any("error", err))
		return c.JSON(http.StatusBadRequest, Response{Message: ErrorBindingRequest.Error()})
	}

	if err := c.Validate(wsRequest); err != nil {
		s.logger.Error("failed to validate wake server request", slog.Any("error", err))
		return c.JSON(http.StatusBadRequest, Response{Message: ErrorValidatingRequest.Error()})
	}
	broadcasts, err := s.broadcastAddresses()
	if err != nil {
		s.logger.Error("failed to get broadcast addresses", slog.Any("error", err))
		return c.JSON(http.StatusInternalServerError, Response{Message: ErrorBroadcastAddress.Error()})
	}

	if len(broadcasts) == 0 {
		s.logger.Error("no broadcast addresses available", slog.Any("broadcasts", broadcasts))
		return c.JSON(http.StatusInternalServerError, Response{Message: ErrorBroadcastAddress.Error()})
	}

	for _, broadcast := range broadcasts {
		if broadcast == nil {
			s.logger.Error("invalid broadcast address")
			return c.JSON(http.StatusInternalServerError, Response{Message: ErrorBroadcastAddress.Error()})
		}

		ts, err := s.newTargetServer(
			"API Request",
			wsRequest.Mac,
			broadcast.String(),
			15*time.Minute,
			wsRequest.Port,
			[]string{},
		)
		if err != nil {
			s.logger.Error("failed to create new target server", slog.Any("error", err))
			return c.JSON(http.StatusInternalServerError, Response{Message: ErrorCreatingTargetServer.Error()})
		}

		wolClient := wol.NewWoLClient(ts)
		if err = wolClient.Wake(); err != nil {
			s.logger.Error("failed to send wake on lan", slog.Any("error", err))
			return c.JSON(http.StatusInternalServerError, Response{Message: ErrorSendingWoLPacket.Error()})
		}
		s.logger.Info("sent wake on lan",
			slog.String("mac", logging.SanitizeString(wsRequest.Mac)),
			slog.Int("port", wsRequest.Port),
			slog.String("broadcast", broadcast.String()))
	}
	return c.JSON(http.StatusCreated, Response{Message: BroadcastWoLSentMessage})
}

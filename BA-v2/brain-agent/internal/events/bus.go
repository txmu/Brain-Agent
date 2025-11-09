package events

import (
	"brain-agent/internal/config"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

// EventBus encapsulates the embedded NATS server and the client connection.
type EventBus struct {
	natsServer *server.Server
	natsClient *nats.Conn
	logger     *slog.Logger
}

// NewEventBus initializes and starts an embedded NATS server and connects a client to it.
func NewEventBus(cfg *config.NATSConfig, logger *slog.Logger) (*EventBus, error) {
	opts := &server.Options{
		Host: "0.0.0.0",
		Port: -1,
		Cluster: server.ClusterOpts{
			Name: "brain-agent-cluster",
			Host: "0.0.0.0",
		},
		Websocket: server.WebsocketOpts{
			Host: "0.0.0.0",
		},
	}

	clientURL, err := url.Parse("nats://" + cfg.ListenAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid nats listen address: %w", err)
	}
	clientPort, err := strconv.Atoi(clientURL.Port())
	if err != nil {
		return nil, fmt.Errorf("invalid nats listen port: %w", err)
	}
	opts.Port = clientPort

	clusterURL, err := url.Parse("nats://" + cfg.ClusterAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid nats cluster address: %w", err)
	}
	clusterPort, err := strconv.Atoi(clusterURL.Port())
	if err != nil {
		return nil, fmt.Errorf("invalid nats cluster port: %w", err)
	}
	opts.Cluster.Port = clusterPort

	websocketURL, err := url.Parse("ws://" + cfg.WebsocketAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid nats websocket address: %w", err)
	}
	websocketPort, err := strconv.Atoi(websocketURL.Port())
	if err != nil {
		return nil, fmt.Errorf("invalid nats websocket port: %w", err)
	}
	opts.Websocket.Port = websocketPort

	// [DEFINITIVE FIX 1] Manually parse routes to bypass the problematic helper function.
	if len(cfg.Routes) > 0 {
		var parsedRoutes []*url.URL
		for _, routeStr := range cfg.Routes {
			routeURL, err := url.Parse(routeStr)
			if err != nil {
				logger.Error("invalid NATS route URL in config, skipping", "route", routeStr, "error", err)
				continue
			}
			parsedRoutes = append(parsedRoutes, routeURL)
		}
		opts.Routes = parsedRoutes
	}

	s, err := server.NewServer(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create nats server: %w", err)
	}
	go s.Start()

	if !s.ReadyForConnections(4 * time.Second) {
		return nil, fmt.Errorf("nats server did not start in time")
	}

	nc, err := nats.Connect(s.ClientURL())
	if err != nil {
		return nil, fmt.Errorf("failed to connect nats client: %w", err)
	}

	bus := &EventBus{
		natsServer: s,
		natsClient: nc,
		logger:     logger.With("component", "eventbus"),
	}

	bus.logger.Info("embedded NATS server started", "client_url", s.ClientURL(), "cluster_url", s.ClusterAddr().String())
	return bus, nil
}

// Publish sends an event to a given subject.
func (b *EventBus) Publish(subject string, data []byte) error {
	if b.natsClient == nil {
		return fmt.Errorf("event bus is not connected")
	}
	return b.natsClient.Publish(subject, data)
}

// Subscribe listens for events on a given subject and executes the handler.
func (b *EventBus) Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error) {
	if b.natsClient == nil {
		return nil, fmt.Errorf("event bus is not connected")
	}
	return b.natsClient.Subscribe(subject, handler)
}

// Shutdown gracefully stops the NATS server and closes the client connection.
// [DEFINITIVE FIX 2] The method is correctly exported with a capital 'S'.
func (b *EventBus) Shutdown() {
	if b.natsClient != nil {
		b.natsClient.Close()
	}
	if b.natsServer != nil {
		b.natsServer.Shutdown()
	}
	b.logger.Info("shut down")
}

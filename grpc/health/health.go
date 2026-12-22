package health

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Server struct {
	server *health.Server
}

func New() *Server {
	srv := health.NewServer()
	srv.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)

	return &Server{
		server: srv,
	}
}

func (s *Server) Register(registrar grpc.ServiceRegistrar) {
	healthpb.RegisterHealthServer(registrar, s.server)
}

//revive:disable-next-line:flag-parameter // Readiness is a state, not a control flag.
func (s *Server) SetReady(ready bool) {
	status := healthpb.HealthCheckResponse_NOT_SERVING

	if ready {
		status = healthpb.HealthCheckResponse_SERVING
	}

	s.server.SetServingStatus("", status)
}

func (s *Server) Shutdown() {
	s.server.Shutdown()
}

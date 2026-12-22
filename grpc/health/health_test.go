package health_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/dz-market/platform/grpc/health"
)

func TestServer_SetReady(t *testing.T) {
	srv, registrar := newServer(t)

	assertStatus(t, registrar, healthpb.HealthCheckResponse_NOT_SERVING)

	srv.SetReady(true)
	assertStatus(t, registrar, healthpb.HealthCheckResponse_SERVING)

	srv.SetReady(false)
	assertStatus(t, registrar, healthpb.HealthCheckResponse_NOT_SERVING)
}

func TestServer_Shutdown(t *testing.T) {
	srv, registrar := newServer(t)

	srv.SetReady(true)
	assertStatus(t, registrar, healthpb.HealthCheckResponse_SERVING)

	srv.Shutdown()
	assertStatus(t, registrar, healthpb.HealthCheckResponse_NOT_SERVING)
}

type healthRegistrar struct {
	server healthpb.HealthServer
}

func (r *healthRegistrar) RegisterService(_ *grpc.ServiceDesc, impl any) {
	server, ok := impl.(healthpb.HealthServer)
	if !ok {
		return
	}

	r.server = server
}

func newServer(t *testing.T) (*health.Server, *healthRegistrar) {
	t.Helper()

	registrar := &healthRegistrar{}
	srv := health.New()
	srv.Register(registrar)

	require.NotNil(t, registrar.server)

	return srv, registrar
}

func assertStatus(t *testing.T, registrar *healthRegistrar, want healthpb.HealthCheckResponse_ServingStatus) {
	t.Helper()

	response, err := registrar.server.Check(t.Context(), &healthpb.HealthCheckRequest{Service: ""})
	require.NoError(t, err)
	require.Equal(t, want, response.GetStatus())
}

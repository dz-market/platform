package redpanda

import (
	"cmp"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redpanda"
)

const defaultImage = "redpandadata/redpanda:v26.2.3"

type Options struct {
	Image string
}

func Start(t *testing.T, opts Options) string {
	t.Helper()

	ctr, err := redpanda.Run(
		t.Context(),
		cmp.Or(opts.Image, defaultImage),
		redpanda.WithAutoCreateTopics(),
	)
	testcontainers.CleanupContainer(t, ctr)

	if err != nil {
		t.Fatalf("start redpanda container: %v", err)
	}

	broker, err := ctr.KafkaSeedBroker(t.Context())
	if err != nil {
		t.Fatalf("get redpanda kafka broker address: %v", err)
	}

	return broker
}

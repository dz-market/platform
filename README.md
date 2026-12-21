<div align="center">

# Platform

Shared Go libraries for services.

[![CI](https://github.com/dz-market/platform/actions/workflows/ci.yml/badge.svg)](https://github.com/dz-market/platform/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/codecov/c/github/dz-market/platform/main)](https://app.codecov.io/gh/dz-market/platform)
[![Go version](https://img.shields.io/github/go-mod/go-version/dz-market/platform?filename=config%2Fgo.mod)](config/go.mod)
[![Release](https://img.shields.io/github/v/release/dz-market/platform)](https://github.com/dz-market/platform/releases)
[![License](https://img.shields.io/github/license/dz-market/platform)](LICENSE)

</div>

## Packages

- [config](config) - configuration loading, validation and value resolution
    - [resolver/vault](config/resolver/vault) - Vault value resolver
- [database/postgres](database/postgres) - connection pool setup and query helpers
- [grpc](grpc) - server helpers and interceptors
- [logctx](logctx) - context attributes for `slog` records
- [logger](logger) - structured logging and context attributes
- [resilience](resilience) - fault tolerance and recovery
    - [health](resilience/health) - monitor dependency health and track service readiness
    - [retry](resilience/retry) - retry operations on transient failures
- [security](security) - application security modules
    - [jwt](security/jwt) - JWT support
- [testkit](testkit) - shared test helpers
    - [integration](testkit/integration) - container setup for integration tests
        - [postgres](testkit/integration/postgres) - PostgreSQL setup with Goose migrations
        - [redpanda](testkit/integration/redpanda) - Redpanda setup
- [vault](vault) - Vault client
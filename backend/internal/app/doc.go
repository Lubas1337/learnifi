// Package app provides the dependency injection container that wires together
// all application layers: domain services, application handlers, and
// infrastructure adapters. It owns the lifecycle of external connections
// (Postgres, Redis, NATS) and ensures proper cleanup on shutdown.
package app

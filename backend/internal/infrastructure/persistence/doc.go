// Package persistence provides database adapter implementations for PostgreSQL
// and Redis. Each adapter implements the corresponding port interface from the
// application layer. Connection initialization includes ping verification and
// structured logging of connection parameters.
package persistence

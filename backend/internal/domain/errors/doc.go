// Package errors provides domain-level sentinel errors and the DomainError
// wrapper type. Sentinel errors (ErrNotFound, ErrAlreadyExists, etc.) represent
// well-known failure conditions. DomainError adds operational context (Op field)
// and supports error chain unwrapping via errors.Is/As.
package errors

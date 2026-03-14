// Package middleware provides HTTP middleware for the chi router.
// Middleware is applied in a specific order in the router: recovery first
// (outermost), then request-id, logger, CORS, and rate-limit (innermost).
package middleware

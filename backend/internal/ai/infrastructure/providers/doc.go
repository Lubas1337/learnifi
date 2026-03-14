// Package providers implements LLM provider adapters behind a Registry
// that maps provider names to factory functions. Ships with built-in
// "openrouter" (OpenAI-compatible) and "stub" (offline testing) providers.
// Custom providers can be registered at runtime via Registry.Register.
package providers

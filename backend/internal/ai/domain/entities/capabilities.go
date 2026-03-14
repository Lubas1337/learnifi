package entities

// Capabilities описывает возможности LLM провайдера.
type Capabilities struct {
	TextCompletion  bool
	Streaming       bool
	ImageInput      bool
	ImageGeneration bool
	FunctionCalling bool
}

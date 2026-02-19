package scorer

// Scorer defines the interface for evaluating LLM outputs.
type Scorer interface {
	Name() string
	Score(expected, actual string) (float64, error)
}

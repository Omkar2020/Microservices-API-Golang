package domain

type Predictor interface {
	Predict(input string) (string, error)
}

type InferenceService struct{}

func (s *InferenceService) Predict(input string) (string, error) {
	// Dummy implementation for illustration purposes
	return "Predicted output for: " + input, nil
}

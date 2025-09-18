package ports

type Predictor interface {
	Predict(input string) (string, error)
}

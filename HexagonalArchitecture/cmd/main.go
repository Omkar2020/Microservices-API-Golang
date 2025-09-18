package main

import (
	"net/http"

	"github.com/Omkar2020/Microservices-API-Golang/HexagonalArchitecture/internal/adapters/http/"
	"github.com/Omkar2020/Microservices-API-Golang/HexagonalArchitecture/internal/domain"
)

func main() {

	service := &domain.InferenceService{}
	//handler := &http.Handler{Predictor: service}
	handler := &http.Handler{Predictor: service}

	http.Handle("/predict", handler)
	http.ListenAndServe(":8083", nil)
}

package httpadapter

import (
	"encoding/json"
	"net/http"

	//"HexagonalArchitecture/internal/ports"
	"github.com/Omkar2020/Microservices-API-Golang/HexagonalArchitecture/internal/ports"
)

type Handler struct {
	Predictor ports.Predictor
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	var req struct{ Input string }

	json.NewDecoder(r.Body).Decode(&req)

	result, err := h.Predictor.Predict(req.Input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"result": result})
}

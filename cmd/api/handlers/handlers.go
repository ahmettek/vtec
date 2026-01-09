package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/ahmettek/vtec/cmd/api/models"
	"github.com/ahmettek/vtec/pkg/vtec"
)

type ValuesHandler struct {
	vtec vtec.Vtec
}

func (v *ValuesHandler) Set(w http.ResponseWriter, r *http.Request) {
	body := &models.SetRequestModel{}
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	v.vtec.Set(body.Key, body.Value)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&models.SetResponseModel{Success: true})
}

func (v *ValuesHandler) Get(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("id")
	val := v.vtec.Get(key)

	if val == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&models.GetResponseModel{Value: *val})
}

func (v *ValuesHandler) Flush(w http.ResponseWriter, r *http.Request) {
	v.vtec.Flush()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&models.FlushResponseModel{Success: true})
}

func NewValuesHandler(v vtec.Vtec) *ValuesHandler {
	return &ValuesHandler{vtec: v}
}

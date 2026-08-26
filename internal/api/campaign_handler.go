package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type operationRequest struct {
	Kind       string
	CampaignID string
	SkidID     string
	Zone       string
	Amount     int
}

func (s *Server) createOperation(writer http.ResponseWriter, request *http.Request) {
	var input operationRequest
	decoder := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	operation := model.Operation{
		Kind: input.Kind, CampaignID: input.CampaignID, SkidID: input.SkidID,
		Zone: input.Zone, Amount: input.Amount, Requested: time.Now().UTC(),
	}
	result := s.runtime.RunOperation(request.Context(), operation)
	status := http.StatusAccepted
	if !result.Accepted {
		status = http.StatusConflict
	}
	payload := map[string]any{
		"operation_id": result.OperationID,
		"accepted":     result.Accepted,
		"state":        result.State,
		"details":      result.Details,
	}
	writeJSON(writer, status, payload)
}

func (s *Server) operations(writer http.ResponseWriter, request *http.Request) {
	values := s.runtime.Operations()
	result := make([]map[string]any, 0, len(values))
	for _, value := range values {
		item := map[string]any{
			"operation_id": value.OperationID,
			"accepted":     value.Accepted,
			"state":        value.State,
			"details":      value.Details,
		}
		if value.Err != nil {
			item["error"] = value.Err.Error()
		}
		result = append(result, item)
	}
	writeJSON(writer, http.StatusOK, result)
}

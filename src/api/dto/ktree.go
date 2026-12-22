package dto

import "jakegodsall/ktree/src/service"

type KTreeResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
}

func ToTreeResponse(s service.KTreeSummary) KTreeResponse {
	return KTreeResponse{
		ID:        s.ID.String(),
		Name:      s.Name,
		Completed: s.Completed,
		Total:     s.Total,
	}
}

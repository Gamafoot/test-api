package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"suscord/internal/domain/entity"
	derr "suscord/internal/domain/errors"
	"suscord/internal/transport/dto"
	"time"
)

func (h *handler) InitEmployeRoutes(mux *http.ServeMux) {
	mux.Handle(http.MethodPost+" /departments/{id}/employees", http.HandlerFunc(h.CreateEmploye))
}

type createEmployeInput struct {
	FullName string     `json:"full_name" validate:"required,min=1,max=200"`
	Position string     `json:"position" validate:"required,min=1,max=200"`
	HiredAt  *time.Time `json:"hired_at,omitempty"`
}

func (h *handler) CreateEmploye(w http.ResponseWriter, r *http.Request) {
	input := createEmployeInput{}

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if err = h.validate.Struct(input); err != nil {
		http.Error(w, "invalid data: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	departmentID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id must be digit", http.StatusBadRequest)
		return
	}

	employe, err := h.service.Employe().Create(r.Context(), uint(departmentID), entity.CreateEmployeInput{
		FullName: input.FullName,
		Position: input.Position,
		HiredAt:  input.HiredAt,
	})
	if err != nil {
		if errors.Is(err, derr.ErrRecordNotFound) {
			http.Error(w, "departament not found", http.StatusNotFound)
			return
		}
		h.logger.Errorw("error h.service.Employe().Create()", "error", err)
		http.Error(w, "unknow error", http.StatusInternalServerError)
		return
	}

	result := dto.NewEmploye(employe)
	err = jsonResponse(w, http.StatusOK, result)
	if err != nil {
		h.logger.Errorw(
			"jsonResponse error",
			"error", err,
			"employe", employe,
		)
	}
}

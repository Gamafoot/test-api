package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"suscord/internal/domain/entity"
	derr "suscord/internal/domain/errors"
	"suscord/internal/transport/dto"
)

func (h *handler) InitDepartmentRoutes(mux *http.ServeMux) {
	mux.Handle(http.MethodGet+" /departments/{id}", http.HandlerFunc(h.GetDetailDepartment))
	mux.Handle(http.MethodPost+" /departments", http.HandlerFunc(h.CreateDepartment))
	mux.Handle(http.MethodPatch+" /departments/{id}", http.HandlerFunc(h.UpdateDepartment))
	mux.Handle(http.MethodDelete+" /departments/{id}", http.HandlerFunc(h.DeleteDepartment))
}

func (h *handler) GetDetailDepartment(w http.ResponseWriter, r *http.Request) {
	var (
		params                = r.URL.Query()
		depth            int  = 1
		includeEmployees bool = true
		err              error
	)

	if len(params.Get("depth")) > 0 {
		depth, err = strconv.Atoi(params.Get("depth"))
		if err != nil {
			http.Error(w, "depth must be digit", http.StatusUnprocessableEntity)
			return
		}
		if depth > 5 {
			http.Error(w, "depth must be less than 5", http.StatusUnprocessableEntity)
			return
		}
	}

	if len(params.Get("include_employees")) > 0 {
		includeEmployees, err = strconv.ParseBool(params.Get("include_employees"))
		if err != nil {
			http.Error(w, "include_employees must be boolean", http.StatusUnprocessableEntity)
			return
		}
	}

	departmentID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id must be digit", http.StatusUnprocessableEntity)
		return
	}

	department, err := h.service.Department().GetDetail(r.Context(), uint(departmentID), entity.GetDetailDepartmentInput{
		Depth:            depth,
		IncludeEmployees: includeEmployees,
	})
	if err != nil {
		if errors.Is(err, derr.ErrRecordNotFound) {
			http.Error(w, "department not found", http.StatusNotFound)
			return
		}
		h.logger.Errorw("error h.service.Department().GetDetail()", "error", err)
		http.Error(w, "unknow error", http.StatusInternalServerError)
		return
	}

	result := dto.NewDetailDepartment(department)
	err = jsonResponse(w, http.StatusOK, result)
	if err != nil {
		h.logger.Errorw(
			"jsonResponse error",
			"error", err,
			"department", department,
		)
	}
}

type createDepartmentInput struct {
	Name     string `json:"name" validate:"required,min=1,max=200"`
	ParentID *uint  `json:"parent_id,omitempty"`
}

func (h *handler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	input := createDepartmentInput{}

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err = h.validate.Struct(input); err != nil {
		http.Error(w, "invalid data: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	department, err := h.service.Department().Create(r.Context(), entity.CreateDepartmentInput{
		Name:     input.Name,
		ParentID: input.ParentID,
	})
	if err != nil {
		h.logger.Errorw("error h.service.Department().Create()", "error", err)
		http.Error(w, "unknow error", http.StatusInternalServerError)
		return
	}

	result := dto.NewDepartment(department)
	err = jsonResponse(w, http.StatusOK, result)
	if err != nil {
		h.logger.Errorw(
			"jsonResponse error",
			"error", err,
			"department", department,
		)
	}
}

type updateDepartmentInput struct {
	Name     *string      `json:"name,omitempty"`
	ParentID optionalUint `json:"parent_id,omitempty"`
}

func (h *handler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	input := updateDepartmentInput{}

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if input.Name == nil && !input.ParentID.Set {
		http.Error(w, "at least one field (name or parent_id) is required", http.StatusUnprocessableEntity)
		return
	}

	departmentID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id must be digit", http.StatusUnprocessableEntity)
		return
	}

	if input.ParentID.Set && input.ParentID.Value != nil {
		if departmentID == int(*input.ParentID.Value) {
			http.Error(w, "you cannot specify yourself as a parent", http.StatusUnprocessableEntity)
			return
		}
	}

	department, err := h.service.Department().Update(r.Context(), uint(departmentID), entity.UpdateDepartmentInput{
		Name:        input.Name,
		ParentID:    input.ParentID.Value,
		ParentIDSet: input.ParentID.Set,
	})
	if err != nil {
		if errors.Is(err, derr.ErrCycleTree) {
			http.Error(w, "cannot move department into its subtree", http.StatusConflict)
			return
		}
		if errors.Is(err, derr.ErrRecordNotFound) {
			http.Error(w, "department not found", http.StatusNotFound)
			return
		}
		h.logger.Errorw("error h.service.Department().Update()", "error", err)
		http.Error(w, "unknow error", http.StatusInternalServerError)
		return
	}

	result := dto.NewDepartment(department)
	err = jsonResponse(w, http.StatusOK, result)
	if err != nil {
		h.logger.Errorw(
			"jsonResponse error",
			"error", err,
			"department", department,
		)
	}
}

func (h *handler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	departmentID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id must be digit", http.StatusUnprocessableEntity)
		return
	}

	err = h.service.Department().Delete(r.Context(), uint(departmentID))
	if err != nil {
		h.logger.Errorw("error h.service.Department().Delete()", "error", err)
		http.Error(w, "unknow error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

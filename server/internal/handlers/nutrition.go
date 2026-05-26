package handlers

import (
	"AuraLift/internal/models"
	"context"
	"encoding/json"
	"net/http"
)

type NutritionService interface {
	GetNutritionInfo(ctx context.Context, dates models.NutritionRequestInfoDateIdentifier, ssoUserID int64) ([]models.NutritionInfo, error)
	PatchNutritionInfo(ctx context.Context, req *models.ChangeNutritionInfoRequest, ssoUserID int64) error
	SetNutritionInfo(ctx context.Context, req models.SaveNutritionInfoRequest, ssoUserID int64) (int64, error)
}

type NutritionHandler struct {
	service NutritionService
}

func NewNutritionHandler(service NutritionService) *NutritionHandler {
	return &NutritionHandler{
		service: service,
	}
}

func (n *NutritionHandler) NutritionHistory() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := getSsoUserID(r, w)
		if uid == 0 {
			return
		}

		req := models.NutritionRequestInfoDateIdentifier{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		history, err := n.service.GetNutritionInfo(r.Context(), req, uid)
		if err != nil {
			if err.Error() == "invalid dates" {
				respondError(w, http.StatusBadRequest, "must be at least one date (before/after)")
				return
			} // TODO
			respondError(w, http.StatusInternalServerError, "internal error")
			return
		}

		responseJSON(w, http.StatusOK, history)
	}
}

// CHANGE WORKS ONLY FOR TODAY
func (n *NutritionHandler) ChangeNutritionInfo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := getSsoUserID(r, w)
		if uid == 0 {
			return
		}

		req := models.ChangeNutritionInfoRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		err := n.service.PatchNutritionInfo(r.Context(), &req, uid)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
}

func (n *NutritionHandler) SetNutritionInfo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := getSsoUserID(r, w)
		if uid == 0 {
			return
		}

		req := models.SaveNutritionInfoRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		nid, err := n.service.SetNutritionInfo(r.Context(), req, uid)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "internal error")
			return
		}

		responseJSON(w, http.StatusCreated, map[string]any{"id": nid})
	}
}

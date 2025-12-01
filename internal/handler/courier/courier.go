package courier

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/Avito-courses/hw-solution1-3/internal/model/courier"
)

type Controller struct {
	service serviceCourier
}

func NewCourierController(service serviceCourier) *Controller {
	return &Controller{service: service}
}

// Get обработчик получения конкретного курьера
func (c *Controller) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid courier ID",
		})
		return
	}

	courier, err := c.service.GetCourier(r.Context(), id)
	if err != nil {
		c.writeError(w, err)
		return
	}

	c.writeJSON(w, http.StatusOK, ModelToResponse(*courier))
}

// GetMany обработчик получения списка всех курьеров
func (c *Controller) GetMany(w http.ResponseWriter, r *http.Request) {
	couriers, err := c.service.GetAllCouriers(r.Context())
	if err != nil {
		c.writeError(w, err)
		return
	}
	responseCouriers := make([]Courier, len(couriers))
	for i, c := range couriers {
		responseCouriers[i] = ModelToResponse(c)
	}

	c.writeJSON(w, http.StatusOK, responseCouriers)
}

// Create обработчик создания нового курьера
func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid JSON",
		})
		return
	}

	if err := req.Validate(); err != nil {
		c.writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	id, err := c.service.CreateCourier(r.Context(), req.ToModel())
	if err != nil {
		c.writeError(w, err)
		return
	}

	c.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id":      id,
		"message": "Courier created successfully",
	})
}

// Update обработчик обновления данных курьера
func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid JSON",
		})
		return
	}

	if err := req.Validate(); err != nil {
		c.writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	err := c.service.UpdateCourier(r.Context(), req.ToModel())
	if err != nil {
		c.writeError(w, err)
		return
	}

	c.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Courier updated successfully",
	})
}

func (c *Controller) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
	}
}

func (c *Controller) writeError(w http.ResponseWriter, err error) {
	message, status := c.mapError(err)
	c.writeJSON(w, status, map[string]string{"error": message})
}

func (c *Controller) mapError(err error) (string, int) {
	switch {
	case errors.Is(err, courier.ErrCourierNotFound):
		return "Courier not found", http.StatusNotFound
	case errors.Is(err, courier.ErrPhoneExists):
		return "Courier with this phone already exists", http.StatusConflict
	default:
		return "Internal server error", http.StatusInternalServerError
	}
}

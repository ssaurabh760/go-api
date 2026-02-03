// Package handlers contains HTTP request handlers
// Handlers are the "controllers" in MVC terminology
package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"interactive-images-api/models"
	"interactive-images-api/storage"
)

// ImageHandler holds dependencies for image-related HTTP handlers
// This pattern is called "dependency injection" - we pass in the store
// rather than creating it inside the handler. This makes testing easier!
type ImageHandler struct {
	store storage.ImageStore // Using the interface, not concrete type
}

// NewImageHandler creates a new ImageHandler with the given store
func NewImageHandler(store storage.ImageStore) *ImageHandler {
	return &ImageHandler{store: store}
}

// APIError is a structured error response
type APIError struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// APIResponse wraps successful responses
type APIResponse struct {
	Data    interface{} `json:"data,omitempty"` // interface{} is like "any" in TypeScript
	Message string      `json:"message,omitempty"`
}

// Helper function to send JSON response
// Notice: lowercase first letter = private (unexported), uppercase = public (exported)
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// Helper function to send error response
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, APIError{Error: http.StatusText(status), Message: message})
}

// generateID creates a simple unique ID
// In production, you'd use UUID or let the database generate it
func generateID() string {
	return time.Now().Format("20060102150405.000000") // Go's weird time format (it's a reference time)
}

// Create handles POST /images
// Creates a new interactive image
func (h *ImageHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Parse JSON body into struct
	var req models.CreateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Validate request
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Create the image model
	now := time.Now()
	image := &models.Image{
		ID:          generateID(),
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		Width:       req.Width,
		Height:      req.Height,
		Hotspots:    req.Hotspots,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Assign IDs to hotspots if not provided
	for i := range image.Hotspots {
		if image.Hotspots[i].ID == "" {
			image.Hotspots[i].ID = generateID() + string(rune('a'+i))
		}
	}

	// Save to store
	if err := h.store.Create(image); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create image: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, APIResponse{Data: image, Message: "Image created successfully"})
}

// GetAll handles GET /images
// Returns all interactive images
func (h *ImageHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	images, err := h.store.GetAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch images: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{Data: images})
}

// GetByID handles GET /images/{id}
// Returns a single image by ID
// Note: ID is passed as parameter for Go < 1.22 compatibility
func (h *ImageHandler) GetByID(w http.ResponseWriter, r *http.Request, id string) {
	if id == "" {
		writeError(w, http.StatusBadRequest, "Image ID is required")
		return
	}

	image, err := h.store.GetByID(id)
	if err != nil {
		if err == storage.ErrNotFound {
			writeError(w, http.StatusNotFound, "Image not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Failed to fetch image: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{Data: image})
}

// Update handles PUT /images/{id}
// Fully updates an existing image
func (h *ImageHandler) Update(w http.ResponseWriter, r *http.Request, id string) {
	if id == "" {
		writeError(w, http.StatusBadRequest, "Image ID is required")
		return
	}

	// Check if image exists
	existing, err := h.store.GetByID(id)
	if err != nil {
		if err == storage.ErrNotFound {
			writeError(w, http.StatusNotFound, "Image not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Parse request
	var req models.CreateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Update fields
	existing.Title = req.Title
	existing.Description = req.Description
	existing.ImageURL = req.ImageURL
	existing.Width = req.Width
	existing.Height = req.Height
	existing.Hotspots = req.Hotspots
	existing.UpdatedAt = time.Now()

	if err := h.store.Update(existing); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update image: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{Data: existing, Message: "Image updated successfully"})
}

// Patch handles PATCH /images/{id}
// Partially updates an existing image (only provided fields)
func (h *ImageHandler) Patch(w http.ResponseWriter, r *http.Request, id string) {
	if id == "" {
		writeError(w, http.StatusBadRequest, "Image ID is required")
		return
	}

	existing, err := h.store.GetByID(id)
	if err != nil {
		if err == storage.ErrNotFound {
			writeError(w, http.StatusNotFound, "Image not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var req models.UpdateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Only update fields that were provided (non-nil pointers)
	// This is why we use *string in UpdateImageRequest
	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.ImageURL != nil {
		existing.ImageURL = *req.ImageURL
	}
	if req.Width != nil {
		existing.Width = *req.Width
	}
	if req.Height != nil {
		existing.Height = *req.Height
	}
	if req.Hotspots != nil {
		existing.Hotspots = req.Hotspots
	}
	existing.UpdatedAt = time.Now()

	if err := h.store.Update(existing); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update image: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{Data: existing, Message: "Image updated successfully"})
}

// Delete handles DELETE /images/{id}
// Removes an image
func (h *ImageHandler) Delete(w http.ResponseWriter, r *http.Request, id string) {
	if id == "" {
		writeError(w, http.StatusBadRequest, "Image ID is required")
		return
	}

	if err := h.store.Delete(id); err != nil {
		if err == storage.ErrNotFound {
			writeError(w, http.StatusNotFound, "Image not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Failed to delete image: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{Message: "Image deleted successfully"})
}

// AddHotspot handles POST /images/{id}/hotspots
// Adds a hotspot to an existing image
func (h *ImageHandler) AddHotspot(w http.ResponseWriter, r *http.Request, id string) {
	if id == "" {
		writeError(w, http.StatusBadRequest, "Image ID is required")
		return
	}

	existing, err := h.store.GetByID(id)
	if err != nil {
		if err == storage.ErrNotFound {
			writeError(w, http.StatusNotFound, "Image not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var hotspot models.Hotspot
	if err := json.NewDecoder(r.Body).Decode(&hotspot); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Generate ID if not provided
	if hotspot.ID == "" {
		hotspot.ID = generateID()
	}

	existing.Hotspots = append(existing.Hotspots, hotspot)
	existing.UpdatedAt = time.Now()

	if err := h.store.Update(existing); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to add hotspot: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, APIResponse{Data: existing, Message: "Hotspot added successfully"})
}

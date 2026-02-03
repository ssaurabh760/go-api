// Package models contains data structures used throughout the application
// In Go, packages are the way to organize code (similar to modules in Python/JS)
package models

import (
	"errors"
	"time"
)

// Image represents an interactive image in our system
// This is a STRUCT - Go's way of defining custom types (like a class without methods)
//
// The `json:"..."` parts are called STRUCT TAGS - they tell Go how to convert
// this struct to/from JSON. For example, `json:"id"` means the ID field becomes "id" in JSON
//
// `json:"id,omitempty"` means: use "id" as the JSON key, and omit this field if it's empty
type Image struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	ImageURL    string    `json:"image_url"`
	Width       int       `json:"width,omitempty"`
	Height      int       `json:"height,omitempty"`
	Hotspots    []Hotspot `json:"hotspots,omitempty"` // Slice (dynamic array) of Hotspots
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Hotspot represents a clickable region on an interactive image
// This is similar to what SlicPix calls "segments" or "bubbles"
type Hotspot struct {
	ID      string  `json:"id"`
	Label   string  `json:"label"`
	X       float64 `json:"x"`      // X coordinate (percentage 0-100)
	Y       float64 `json:"y"`      // Y coordinate (percentage 0-100)
	Width   float64 `json:"width"`  // Width (percentage)
	Height  float64 `json:"height"` // Height (percentage)
	LinkURL string  `json:"link_url,omitempty"`
	Content string  `json:"content,omitempty"` // HTML/text content for the popup
}

// CreateImageRequest is what clients send when creating a new image
// We use separate structs for requests to control what fields clients can set
type CreateImageRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	ImageURL    string    `json:"image_url"`
	Width       int       `json:"width,omitempty"`
	Height      int       `json:"height,omitempty"`
	Hotspots    []Hotspot `json:"hotspots,omitempty"`
}

// UpdateImageRequest is for partial updates (PATCH)
// Using pointers (*string) allows us to distinguish between "not provided" and "empty string"
type UpdateImageRequest struct {
	Title       *string   `json:"title,omitempty"`
	Description *string   `json:"description,omitempty"`
	ImageURL    *string   `json:"image_url,omitempty"`
	Width       *int      `json:"width,omitempty"`
	Height      *int      `json:"height,omitempty"`
	Hotspots    []Hotspot `json:"hotspots,omitempty"`
}

// Validate checks if the CreateImageRequest has required fields
// In Go, methods are defined outside the struct, with a "receiver" (c CreateImageRequest)
func (c CreateImageRequest) Validate() error {
	if c.Title == "" {
		return ErrTitleRequired
	}
	if c.ImageURL == "" {
		return ErrImageURLRequired
	}
	return nil
}

// Custom errors - Go uses explicit error handling (no try/catch)
// errors are just values that implement the error interface
var (
	ErrTitleRequired    = errors.New("title is required")
	ErrImageURLRequired = errors.New("image_url is required")
)

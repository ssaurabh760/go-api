// Package storage provides data persistence for the application
// Starting with in-memory storage, but designed to be swappable with DynamoDB, PostgreSQL, etc.
package storage

import (
	"errors"
	"sync"
	"time"

	"interactive-images-api/models"
)

// Common errors
var (
	ErrNotFound      = errors.New("image not found")
	ErrAlreadyExists = errors.New("image already exists")
)

// ImageStore is an INTERFACE - Go's way of defining behavior without implementation
// Any type that has these methods automatically implements this interface (no "implements" keyword!)
// This is called "implicit interface satisfaction" and is a key Go concept
//
// Why use interfaces? So we can swap implementations:
// - MemoryStore for development/testing
// - DynamoDBStore for production
// - PostgresStore for relational needs
type ImageStore interface {
	Create(image *models.Image) error
	GetByID(id string) (*models.Image, error)
	GetAll() ([]*models.Image, error)
	Update(image *models.Image) error
	Delete(id string) error
}

// MemoryStore implements ImageStore using an in-memory map
// This is perfect for development and testing
type MemoryStore struct {
	// sync.RWMutex is a read-write lock for thread safety
	// Multiple goroutines can read simultaneously, but only one can write
	// This is crucial because Go is designed for concurrent programming
	mu     sync.RWMutex
	images map[string]*models.Image
}

// NewMemoryStore creates a new in-memory store
// In Go, "constructors" are just functions that return the type
// Convention: function named New<Type> or New()
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		images: make(map[string]*models.Image), // make() initializes maps and slices
	}
}

// Create adds a new image to the store
// The receiver (s *MemoryStore) is like "self" or "this" in other languages
// Using pointer receiver (*MemoryStore) because we're modifying the store
func (s *MemoryStore) Create(image *models.Image) error {
	s.mu.Lock()         // Lock for writing
	defer s.mu.Unlock() // defer ensures Unlock runs when function exits (like finally)

	if _, exists := s.images[image.ID]; exists {
		return ErrAlreadyExists
	}

	// Store a copy to prevent external modification
	imageCopy := *image
	s.images[image.ID] = &imageCopy
	return nil
}

// GetByID retrieves an image by its ID
func (s *MemoryStore) GetByID(id string) (*models.Image, error) {
	s.mu.RLock() // RLock for reading (allows multiple readers)
	defer s.mu.RUnlock()

	image, exists := s.images[id]
	if !exists {
		return nil, ErrNotFound
	}

	// Return a copy to prevent external modification of stored data
	imageCopy := *image
	return &imageCopy, nil
}

// GetAll retrieves all images
func (s *MemoryStore) GetAll() ([]*models.Image, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Pre-allocate slice with known capacity for efficiency
	// make([]Type, length, capacity) - length=0, capacity=len(s.images)
	result := make([]*models.Image, 0, len(s.images))

	for _, image := range s.images {
		imageCopy := *image
		result = append(result, &imageCopy)
	}

	return result, nil
}

// Update modifies an existing image
func (s *MemoryStore) Update(image *models.Image) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.images[image.ID]; !exists {
		return ErrNotFound
	}

	image.UpdatedAt = time.Now()
	imageCopy := *image
	s.images[image.ID] = &imageCopy
	return nil
}

// Delete removes an image by ID
func (s *MemoryStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.images[id]; !exists {
		return ErrNotFound
	}

	delete(s.images, id) // Built-in delete function for maps
	return nil
}

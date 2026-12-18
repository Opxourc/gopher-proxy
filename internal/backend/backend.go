package backend

import (
	"net/url"
	"sync/atomic"
	"uuid"
)

// Backend is a server that handles forwarded requests and returns a response.
// This server is often hosted somewhere else not related to the proxy application.
type Backend struct {
	ID             uuid.UUID
	URL            *url.URL
	Alive          atomic.Bool
	ActiveRequests atomic.Int64
	Weight         int
	CurrentWeight  int
}

// clone copies the backend state and URL.
// The caller must synchronize access to CurrentWeight.
func (b *Backend) clone() *Backend {
	cloned := &Backend{
		ID:            b.ID,
		Weight:        b.Weight,
		CurrentWeight: b.CurrentWeight,
	}
	cloned.SetAlive(b.IsAlive())
	cloned.ActiveRequests.Store(b.GetActiveRequests())
	if b.URL != nil {
		target := *b.URL
		if user := target.User; user != nil {
			if password, ok := user.Password(); ok {
				target.User = url.UserPassword(user.Username(), password)
			} else {
				target.User = url.User(user.Username())
			}
		}
		cloned.URL = &target
	}
	return cloned
}

// NewBackend creates a new backend that represents the specific URL.
func NewBackend(rawURL string) (*Backend, error) {
	url, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	backend := &Backend{
		ID:            uuid.New(),
		URL:           url,
		Weight:        1,
		CurrentWeight: 0,
	}
	backend.Alive.Store(true)
	backend.ActiveRequests.Store(0)
	return backend, nil
}

// IsActive returns whether the Backend is alive or not.
func (b *Backend) IsAlive() bool {
	return b.Alive.Load()
}

// SetAlive sets the Active bool for the Backend.
func (b *Backend) SetAlive(alive bool) {
	b.Alive.Store(alive)
}

// IncrementRequests increases the count of active requests by 1.
func (b *Backend) IncrementRequests() {
	b.ActiveRequests.Add(1)
}

// DecrementRequests decreases the count of active requests by 1.
// The active number of requests will never fall below 0.
func (b *Backend) DecrementRequests() {
	if b.GetActiveRequests()-1 < 0 {
		return
	}
	b.ActiveRequests.Add(-1)
}

// GetActiveRequests returns the current count of active requests for this backend.
func (b *Backend) GetActiveRequests() int64 {
	return b.ActiveRequests.Load()
}

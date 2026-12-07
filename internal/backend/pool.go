package backend

// BackendPool is a collection of Backends that can be used by the reverse proxy.
type BackendPool struct {
	Backends []*Backend

	// Current is the currently selected index in Backends.
	// It acts as the selector of what backend to choose during distribution.
	Current uint64
}

func (bp *BackendPool) AddBackend(backend *Backend) {
	bp.Backends = append(bp.Backends, backend)
}

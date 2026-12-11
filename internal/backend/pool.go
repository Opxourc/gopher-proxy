package backend

// BackendPool is a collection of Backends that can be used by the reverse proxy.
type BackendPool struct {
	Backends []*Backend
}

// AddBackend adds a Backend to the BackendPool.
func (bp *BackendPool) AddBackend(backend *Backend) {
	bp.Backends = append(bp.Backends, backend)
}

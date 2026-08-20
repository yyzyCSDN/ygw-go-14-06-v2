package exportstream

// Export groups the domain-facing operation used by this service.
type ExportRecord struct {
	ID     string
	Status string
}

func (r ExportRecord) Label() string {
	if r.Status == "" {
		return r.ID
	}
	return r.ID + ":" + r.Status
}

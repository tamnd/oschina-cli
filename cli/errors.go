package cli

// isNotFound reports whether err signals a not-found condition.
// OSChina's XML API always returns 200, so this is kept for structural parity
// with other *-cli packages and in case future commands need it.
func isNotFound(_ error) bool {
	return false
}

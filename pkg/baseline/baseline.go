// Package baseline handles saving and loading schema snapshots to/from disk.
// Baselines are stored as JSON files keyed by a sanitized URL hash.
//
// Sprint work (Apr 19 – May 2):
//   - Implement Save(dir, url string, s *schema.Schema) error
//   - Implement Load(dir, url string) (*schema.Schema, error)
//   - Add metadata: timestamp, URL, driftguard version
package baseline

import "github.com/driven-solutions/driftguard/pkg/schema"

// Snapshot wraps a schema with metadata about when and where it was captured.
type Snapshot struct {
	URL       string         `json:"url"`
	CapturedAt string        `json:"captured_at"`
	Version   string         `json:"version"`
	Schema    *schema.Schema `json:"schema"`
}

// Save persists a schema snapshot to the given directory.
// The file is named based on a hash of the URL.
// TODO: implement during sprint
func Save(dir, url string, s *schema.Schema) error {
	panic("not implemented")
}

// Load reads a previously saved snapshot from the given directory.
// Returns an error if no baseline exists for the given URL.
// TODO: implement during sprint
func Load(dir, url string) (*Snapshot, error) {
	panic("not implemented")
}

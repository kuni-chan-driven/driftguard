// Package reporter formats drift detection results for different output targets.
// Supported formats: text (human-readable), json, github (GitHub Actions annotations).
//
// Sprint work (Apr 19 – May 2):
//   - Implement Text reporter (default)
//   - Implement JSON reporter
//   - Implement GitHub Actions annotation reporter
package reporter

import (
	"io"

	"github.com/driven-solutions/driftguard/pkg/schema"
)

// Format represents an output format for drift reports.
type Format string

const (
	FormatText   Format = "text"
	FormatJSON   Format = "json"
	FormatGitHub Format = "github"
)

// Reporter writes drift diff results to an output stream.
type Reporter interface {
	Report(w io.Writer, diff *schema.Diff) error
}

// New returns a Reporter for the given format string.
// TODO: implement during sprint
func New(format string) (Reporter, error) {
	panic("not implemented")
}

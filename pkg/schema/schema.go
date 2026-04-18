// Package schema provides JSON schema inference and diffing capabilities.
// Given a JSON value (as []byte), it infers a structural schema that describes
// the shape of the data — field names, types, nullability, and nesting.
//
// Sprint work (Apr 19 – May 2):
//   - Implement Infer(data []byte) (*Schema, error)
//   - Implement Diff(a, b *Schema) (*Diff, error)
//   - Handle arrays, nested objects, nullable fields
package schema

// Schema represents the inferred structure of a JSON response.
// Implementation is the core sprint deliverable.
type Schema struct {
	// TODO: define schema representation
}

// Diff represents the structural differences between two schemas.
type Diff struct {
	// TODO: define diff representation
}

// Infer infers the JSON schema from raw JSON bytes.
// TODO: implement during sprint
func Infer(data []byte) (*Schema, error) {
	panic("not implemented")
}

// DiffSchemas compares two schemas and returns their structural diff.
// TODO: implement during sprint
func DiffSchemas(a, b *Schema) (*Diff, error) {
	panic("not implemented")
}

// HasChanges returns true if the diff contains any structural changes.
func (d *Diff) HasChanges() bool {
	return false // TODO: implement
}

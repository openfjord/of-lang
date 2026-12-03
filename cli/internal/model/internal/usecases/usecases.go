// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"slices"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/diag"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/engine"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/load"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/suite"
	"github.com/openfjord/of-lang/cli/internal/model/internal/usecases/value"
)

// ListManifestNames returns the file names a package manifest may have.
func ListManifestNames() []string {
	return slices.Clone(load.ManifestNames)
}

// ReadPackageName returns the name a manifest gives its package, or an empty
// string if it gives none.
func ReadPackageName(file string, data []byte) string {
	return load.ReadPackageName(file, data)
}

// SortDiagnostics returns diagnostics in the order they are shown.
func SortDiagnostics(ds []definitions.Diagnostic) []definitions.Diagnostic {
	return diag.Sort(ds)
}

// FormatValue returns a value as text.
func FormatValue(v definitions.Value) string {
	return value.Format(v)
}

// ConvertValueToPlain returns a value as plain Go data, for JSON output.
func ConvertValueToPlain(v definitions.Value) any {
	return value.ConvertToPlain(v)
}

// DescribeFact returns a fact as an English sentence.
func DescribeFact(w definitions.World, f definitions.Fact) string {
	return engine.DescribeFact(w, f)
}

// IdentifyFact returns a key that identifies a fact uniquely.
func IdentifyFact(f definitions.Fact) string {
	return engine.IdentifyFact(f)
}

// IsStated reports whether a fact holds because the facts state it.
func IsStated(r definitions.Reason) bool {
	return engine.IsStated(r)
}

// HasPassed reports whether a test passed.
func HasPassed(o definitions.Outcome) bool {
	return suite.HasPassed(o)
}

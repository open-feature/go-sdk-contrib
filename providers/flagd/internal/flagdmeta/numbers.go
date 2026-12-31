package flagdmeta

import "math"

// WholeNumbers turns every whole number in flag metadata that fits an int64 into
// one, in place, and returns the metadata, so that FlagMetadata.GetInt reads it.
// Other numbers stay float64. It is for metadata only, never for flag values,
// and only for a map nothing else reads yet.
//
// flagd does not keep the difference between 10 and 10.0, so neither does this.
func WholeNumbers(metadata map[string]any) map[string]any {
	for key, value := range metadata {
		// NaN differs from its truncation and the infinities are out of range.
		// math.MaxInt64 rounds up to 2^63 as a float64, which does not fit.
		if n, ok := value.(float64); ok && n == math.Trunc(n) && n >= math.MinInt64 && n < math.MaxInt64 {
			metadata[key] = int64(n)
		}
	}
	return metadata
}

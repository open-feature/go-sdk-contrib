package tck

// SpecRevision is the open-feature/spec commit the executed conformance assets
// came from, and SpecRelease the tag of the assets module at that commit, which
// is the version go.mod pins.
//
// Both are written by hand. A library package's test binary carries no module
// build information, and the TCK always runs inside one, so there is nothing to
// read them from at run time; TestSpecRevisionIsRecorded compares them with
// go.mod and fails when the pin moves without them.
//
// They are labels, not the enforcement. What guarantees that an adopter's run
// parsed the assets named here is canonicalAssetsDigest in assets.go, checked
// inside Run: an adoption is a module of its own and resolves the assets across
// its own dependency graph, which a test of this module cannot speak for.
const (
	SpecRevision = "10b1a610ed0afe6bf0e38b441d7362f5a76cb47d"
	SpecRelease  = "specification/assets/provider-tck/v0.1.0"
)

// SpecModulePath is the module the conformance assets come from.
const SpecModulePath = "github.com/open-feature/spec/specification/assets/provider-tck"

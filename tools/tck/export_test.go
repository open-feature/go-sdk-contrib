package tck

// The external self-tests drive the same in-memory backend as
// TestInMemoryProvider, so they share its controls and its capability list
// rather than restating them.
type PlainMemoryControl = plainMemoryControl

var InMemoryCapabilities = inMemoryCapabilities

var InMemoryBackend = inMemoryBackend

var ValidateReport = validateReport

// The external self-tests read reports as a consumer would, which needs the
// types, unexported because no public function uses them.
type Report = conformanceReport

const SpecModulePath = specModulePath

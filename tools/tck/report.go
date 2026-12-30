package tck

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// ReportDirEnv names the directory a conformance report is written to.
//
// It is an environment variable rather than an option so that emitting a
// report is a property of the run and not of the code: CI sets it, a developer
// running the suite locally does not, and no adopter has to change a line to
// publish one. A suite writes <dir>/<name>.json and <dir>/<name>.ndjson, so
// several suites in one test binary — flagd's RPC and in-process resolvers,
// say — each produce their own pair of files without colliding.
//
// Unset means no report, which is the default and is not an error. A partial
// run and one with no result write none either, and a suite removes what an
// earlier run left under its name before it starts.
const ReportDirEnv = "TCK_REPORT_DIR"

// reportSchemaVersion is the major version of the report schema this emitter
// produces. See specification/assets/provider-tck/report/.
const reportSchemaVersion = "1"

// conformanceReport is one run of the suite against one provider in one configuration.
//
// It is an envelope. It identifies what was tested and what the provider
// claims, and it points at the results; it does not contain them. The results
// are Cucumber Messages, written alongside this document, because per-scenario
// outcomes, tags, Scenario Outline row identity and the executed feature source
// are all already specified there. Restating them here would create a second
// format to maintain and two places for the same fact to disagree.
//
// The field names and shape are fixed by the schema in the specification
// repository; this type is deliberately a transcription of it rather than a
// convenient Go representation, because the point of the format is that four
// languages emit the same thing.
type conformanceReport struct {
	SchemaVersion string            `json:"schemaVersion"`
	Provider      reportProvider    `json:"provider"`
	SDK           reportSDK         `json:"sdk"`
	TCK           reportTCK         `json:"tck"`
	Backend       reportBackend     `json:"backend"`
	Declaration   reportDeclaration `json:"declaration"`
	Verdict       reportVerdict     `json:"verdict"`

	// KnownDeviations are the defects the provider author acknowledges, from
	// tck.WithKnownDeviations. Each names the unclaimed capability or the
	// failing basic scenario it explains, and none changes the verdict. An
	// outdated one, whose basic scenario passes, is left out.
	//
	// Omitted when there are none, which is silence rather than a claim of
	// having no known gaps.
	KnownDeviations []KnownDeviation `json:"knownDeviations,omitempty"`

	Results reportResults `json:"results"`
}

type reportProvider struct {
	Name          string `json:"name"`
	Version       string `json:"version,omitempty"`
	Language      string `json:"language"`
	Configuration string `json:"configuration,omitempty"`
}

type reportSDK struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type reportTCK struct {
	Implementation string `json:"implementation"`
	Version        string `json:"version"`
	SpecRevision   string `json:"specRevision"`
	SpecRelease    string `json:"specRelease,omitempty"`
}

// reportBackend is what the provider was pointed at, and how the suite drove
// it.
//
// Always emitted, and the schema requires it: a provider with no backend still
// had its flag state manipulated somehow, and which of the two ways that was is
// the single most important thing a reader needs in order to know what the
// results are worth. The old shape made the block omissible, which made the one
// value most worth knowing -- in-process, the case the enum exists for -- the
// one that could never appear.
type reportBackend struct {
	// Description is free text for a person, as the control reports itself.
	Description string `json:"description,omitempty"`

	// BackendType is which path the control drove the backend over, as the
	// control states it through BackendTyper. A control that states none is
	// BackendTypeCustom; nothing here infers it from the control's type.
	BackendType BackendType `json:"backendType"`
}

// reportDeclaration is the capability set the provider claims.
//
// An input to reading the results rather than a summary of them: each
// capability here was tested, since a claim nothing can test is refused before
// the run, and the results say why a scenario was skipped.
type reportDeclaration struct {
	// Declared is every capability this configuration claims, as Gherkin tags
	// including the leading at-sign. A canonical scenario tagged with anything
	// absent from this list is skipped in the results.
	//
	// Never nil: a provider that claims nothing states an empty list, which is
	// a claim, whereas null would be silence.
	Declared []string `json:"declared"`
}

// reportVerdict is the two results of the run, "passed" or "failed", as the test
// command decided them.
type reportVerdict struct {
	Conformance string `json:"conformance"`
	// OwnTests is present when the suite configures extension feature files with
	// WithFeatures, even if none loads or none is found, and left out otherwise:
	// steps alone test nothing.
	OwnTests string `json:"ownTests,omitempty"`
}

// reportResults says where the executed results live and in what format.
//
// Referenced rather than inlined because a Messages stream carries the feature
// sources and so is far larger than this envelope, and because a consumer
// deciding whether it cares about a report should not have to fetch a whole run
// to find out.
type reportResults struct {
	Format string `json:"format"`
	// FormatVersion is the Cucumber Messages release these results were
	// produced against.
	//
	// Messages is versioned and implementations pin different releases -- this
	// one builds against messages/go/v34 while cucumber-jvm ships a
	// considerably later one -- and the message types differ between them.
	// Without recording it a consumer validating this stream has to guess which
	// schema to validate against, and guessing wrong is worse than not checking:
	// a later schema accepts messages this producer could not have emitted,
	// while an earlier one rejects messages that are perfectly valid.
	FormatVersion string `json:"formatVersion,omitempty"`
	// Location is a path relative to this document. It is a bare filename with
	// no separator in it, so the same envelope reads correctly whatever wrote
	// it.
	Location string `json:"location"`
	// Digest covers the results payload byte for byte, as sha256:<hex>, so a
	// consumer can tell that what it fetched is what this envelope describes.
	Digest string `json:"digest,omitempty"`
}

// buildReport assembles the envelope around a results payload already written.
// own is nil when the suite configures no extension feature files.
func (r *runner) buildReport(location, digest string, conformance, own *phase) conformanceReport {
	declared := r.caps.sorted()
	tags := make([]string, 0, len(declared))
	for _, capability := range declared {
		tags = append(tags, capability.Tag())
	}

	verdict := reportVerdict{Conformance: verdictOf(conformance.passed)}
	if own != nil {
		verdict.OwnTests = verdictOf(own.passed)
	}
	deviations, _ := r.splitDeviations(conformance.results)

	return conformanceReport{
		SchemaVersion: reportSchemaVersion,
		Provider: reportProvider{
			Name:          r.observedProviderName(),
			Language:      "go",
			Configuration: r.cfg.Name,
		},
		SDK: reportSDK{Name: goSDKModule, Version: moduleVersion(goSDKModule)},
		TCK: reportTCK{
			Implementation: tckImplementation,
			Version:        tckVersion(),
			SpecRevision:   SpecRevision,
			SpecRelease:    SpecRelease,
		},
		Backend: reportBackend{
			Description: r.cfg.Control.Description(),
			BackendType: backendTypeOf(r.cfg.Control),
		},
		Declaration:     reportDeclaration{Declared: tags},
		Verdict:         verdict,
		KnownDeviations: deviations,
		Results: reportResults{
			Format:        resultsFormatCucumberMessages,
			FormatVersion: messagesProtocolVersion(),
			Location:      location,
			Digest:        digest,
		},
	}
}

func verdictOf(passed bool) string {
	if passed {
		return "passed"
	}
	return "failed"
}

// removeReport removes what an earlier run of this suite left in the report
// directory, so that a run that writes no report leaves none behind.
func removeReport(name string) error {
	dir := strings.TrimSpace(os.Getenv(ReportDirEnv))
	if dir == "" || name == "" {
		return nil
	}
	for _, extension := range []string{".json", ".ndjson"} {
		err := os.Remove(filepath.Join(dir, reportBaseName(name)+extension))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// observedProviderName is what the provider called itself, falling back to the
// suite name when no scenario ever registered one -- which happens when every
// scenario was skipped, and is worth reporting as the suite name rather than as
// an empty string the schema would reject.
func (r *runner) observedProviderName() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.providerName != "" {
		return r.providerName
	}
	return r.cfg.Name
}

const (
	goSDKModule       = "github.com/open-feature/go-sdk"
	tckImplementation = "go-sdk-contrib/tools/tck"
)

// writeReport emits the report if ReportDirEnv is set.
//
// One run writes two files: the results payload as Cucumber Messages ndjson,
// and the envelope naming and digesting it. Everything is checked and encoded
// before anything is written; see publishReport for how.
//
// A failure to write is reported as a test failure rather than logged and
// ignored. CI that asked for a report and silently did not get one is how a
// publishing pipeline ends up serving a stale result forever.
func (r *runner) writeReport(conformance, own *phase) {
	dir := strings.TrimSpace(os.Getenv(ReportDirEnv))
	if dir == "" {
		return
	}
	if !conformance.complete || (own != nil && !own.complete) {
		r.t.Logf("tck [%s]: no conformance report: the run is partial", r.cfg.Name)
		return
	}
	// A report with no "failed" in it says the command passed. A step, factory or
	// control that fails the caller's test makes that untrue.
	failed := !conformance.passed || (own != nil && !own.passed)
	if conformance.outside || (own != nil && own.outside) || (r.t.Failed() && !failed) {
		r.t.Logf("tck [%s]: no conformance report: the test that called tck.Run was failed outside "+
			"the scenarios, so the two results do not say how the command ends", r.cfg.Name)
		return
	}

	results := conformance.messages.bytes()
	if len(results) != 0 && own != nil {
		merged, err := mergeStreams(results, own.messages.bytes())
		if err != nil {
			r.t.Errorf("tck [%s]: could not join the results of the two runs: %v", r.cfg.Name, err)
			return
		}
		results = merged
	}
	if len(results) == 0 {
		r.t.Errorf("tck [%s]: the Cucumber Messages formatter produced nothing, so there "+
			"are no results to report; an envelope pointing at an empty payload would be worse "+
			"than no report", r.cfg.Name)
		return
	}

	base := reportBaseName(r.cfg.Name)
	location := base + ".ndjson"

	sum := sha256.Sum256(results)
	report := r.buildReport(location, "sha256:"+hex.EncodeToString(sum[:]), conformance, own)

	if report.SDK.Version == "" {
		r.t.Errorf("tck [%s]: no conformance report: the version of %s cannot be established, "+
			"because go list -m did not answer", r.cfg.Name, goSDKModule)
		return
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		r.t.Errorf("tck [%s]: could not encode the conformance report: %v", r.cfg.Name, err)
		return
	}
	data = append(data, '\n')

	if err := publishReport(dir, base, results, data); err != nil {
		r.t.Errorf("tck [%s]: could not write the conformance report to %s: %v", r.cfg.Name, dir, err)
		return
	}

	r.t.Logf("tck [%s]: conformance report written to %s, results to %s",
		r.cfg.Name, filepath.Join(dir, base+".json"), filepath.Join(dir, location))
}

// publishReport writes the two files whole or not at all. Both are written under
// temporary names and then renamed, the envelope last, since it is what says
// there is a report. On an error neither is left.
func publishReport(dir, base string, results, envelope []byte) (err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	files := []struct {
		name string
		data []byte
	}{{base + ".ndjson", results}, {base + ".json", envelope}}

	temporary := make([]string, 0, len(files))
	defer func() {
		if err == nil {
			return
		}
		// Best effort: the error being returned is the one to act on.
		for _, path := range temporary {
			_ = os.Remove(path)
		}
		for _, file := range files {
			_ = os.Remove(filepath.Join(dir, file.name))
		}
	}()

	for _, file := range files {
		temp, err := os.CreateTemp(dir, file.name+".*.tmp")
		if err != nil {
			return err
		}
		temporary = append(temporary, temp.Name())
		_, err = temp.Write(file.data)
		// CreateTemp makes a file only its owner can read.
		if err := errors.Join(err, temp.Chmod(0o644), temp.Close()); err != nil {
			return err
		}
	}
	for i, file := range files {
		if err := os.Rename(temporary[i], filepath.Join(dir, file.name)); err != nil {
			return err
		}
	}
	return nil
}

// reportClaims is which test of this binary writes each pair of report files.
var reportClaims = struct {
	sync.Mutex
	byStem map[string]reportClaim
}{byStem: map[string]reportClaim{}}

type reportClaim struct {
	test    string
	running bool
}

// claimReport refuses a suite whose report files another suite of this test
// binary writes: two names can make one file name, and one run would replace or
// remove the other's report. The same test running again, as under -count, is
// the same suite. Separate test binaries cannot see each other.
func claimReport(t *testing.T, name string) error {
	dir := strings.TrimSpace(os.Getenv(ReportDirEnv))
	if dir == "" || name == "" {
		return nil
	}
	stem, err := filepath.Abs(filepath.Join(dir, reportBaseName(name)))
	if err != nil {
		return err
	}

	reportClaims.Lock()
	defer reportClaims.Unlock()

	if claim, taken := reportClaims.byStem[stem]; taken && (claim.running || claim.test != t.Name()) {
		return fmt.Errorf("another suite of this test binary writes %s.json, in %s: give the suites "+
			"names that differ in more than punctuation", reportBaseName(name), claim.test)
	}
	reportClaims.byStem[stem] = reportClaim{test: t.Name(), running: true}
	t.Cleanup(func() {
		reportClaims.Lock()
		defer reportClaims.Unlock()
		reportClaims.byStem[stem] = reportClaim{test: t.Name()}
	})
	return nil
}

// reportBaseName turns a suite name into the stem both report files share.
//
// Suite names are chosen to read well in failure messages rather than to be
// path-safe, so anything that is not obviously safe becomes a hyphen. Without
// this a suite named "flagd/rpc" would silently write outside the directory it
// was given.
func reportBaseName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	cleaned := strings.Trim(b.String(), "-.")
	if cleaned == "" {
		cleaned = "report"
	}
	return cleaned
}

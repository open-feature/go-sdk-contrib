package tck

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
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

// Report is one run of the suite against one provider in one configuration.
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
type Report struct {
	SchemaVersion string            `json:"schemaVersion"`
	Provider      ReportProvider    `json:"provider"`
	SDK           ReportSDK         `json:"sdk"`
	TCK           ReportTCK         `json:"tck"`
	Backend       ReportBackend     `json:"backend"`
	Declaration   ReportDeclaration `json:"declaration"`
	Verdict       ReportVerdict     `json:"verdict"`

	// KnownDeviations are the defects the provider author acknowledges, from
	// tck.WithKnownDeviations. Each names the unclaimed capability or the
	// failing basic scenario it explains, and none changes the verdict. An
	// outdated one, whose basic scenario passes, is left out.
	//
	// Omitted when there are none, which is silence rather than a claim of
	// having no known gaps.
	KnownDeviations []KnownDeviation `json:"knownDeviations,omitempty"`

	Results ReportResults `json:"results"`
}

type ReportProvider struct {
	Name          string `json:"name"`
	Version       string `json:"version,omitempty"`
	Language      string `json:"language"`
	Configuration string `json:"configuration,omitempty"`
}

type ReportSDK struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type ReportTCK struct {
	Implementation string `json:"implementation"`
	Version        string `json:"version"`
	SpecRevision   string `json:"specRevision"`
	SpecRelease    string `json:"specRelease,omitempty"`
}

// ReportBackend is what the provider was pointed at, and how the suite drove
// it.
//
// Always emitted, and the schema requires it: a provider with no backend still
// had its flag state manipulated somehow, and which of the two ways that was is
// the single most important thing a reader needs in order to know what the
// results are worth. The old shape made the block omissible, which made the one
// value most worth knowing -- in-process, the case the enum exists for -- the
// one that could never appear.
type ReportBackend struct {
	// Description is free text for a person, as the control reports itself.
	Description string `json:"description,omitempty"`

	// BackendType is which path the control drove the backend over, as the
	// control states it through BackendTyper. A control that states none is
	// BackendTypeCustom; nothing here infers it from the control's type.
	BackendType BackendType `json:"backendType"`
}

// ReportDeclaration is the capability set the provider claims.
//
// An input to reading the results rather than a summary of them: each
// capability here was tested, since a claim nothing can test is refused before
// the run, and the results say why a scenario was skipped.
type ReportDeclaration struct {
	// Declared is every capability this configuration claims, as Gherkin tags
	// including the leading at-sign. A canonical scenario tagged with anything
	// absent from this list is skipped in the results.
	//
	// Never nil: a provider that claims nothing states an empty list, which is
	// a claim, whereas null would be silence.
	Declared []string `json:"declared"`
}

// ReportVerdict is the two results of the run, "passed" or "failed", as the test
// command decided them.
type ReportVerdict struct {
	Conformance string `json:"conformance"`
	// OwnTests is present when the suite configures extension feature files with
	// WithFeatures, even if none of them loads, and left out otherwise: steps
	// alone test nothing.
	OwnTests string `json:"ownTests,omitempty"`
}

// ReportResults says where the executed results live and in what format.
//
// Referenced rather than inlined because a Messages stream carries the feature
// sources and so is far larger than this envelope, and because a consumer
// deciding whether it cares about a report should not have to fetch a whole run
// to find out.
type ReportResults struct {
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
func (r *runner) buildReport(location, digest string, conformance, own *phase) Report {
	declared := r.caps.sorted()
	tags := make([]string, 0, len(declared))
	for _, capability := range declared {
		tags = append(tags, capability.Tag())
	}

	verdict := ReportVerdict{Conformance: verdictOf(conformance.passed)}
	if own != nil {
		verdict.OwnTests = verdictOf(own.passed)
	}
	deviations, _ := r.splitDeviations(conformance.results)

	return Report{
		SchemaVersion: reportSchemaVersion,
		Provider: ReportProvider{
			Name:          r.observedProviderName(),
			Language:      "go",
			Configuration: r.cfg.Name,
		},
		SDK: ReportSDK{Name: goSDKModule, Version: sdkVersion()},
		TCK: ReportTCK{
			Implementation: tckImplementation,
			Version:        tckVersion(),
			SpecRevision:   SpecRevision,
		},
		Backend: ReportBackend{
			Description: r.cfg.Control.Description(),
			BackendType: backendTypeOf(r.cfg.Control),
		},
		Declaration:     ReportDeclaration{Declared: tags},
		Verdict:         verdict,
		KnownDeviations: deviations,
		Results: ReportResults{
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
	tckModule         = "github.com/open-feature/go-sdk-contrib/tools/tck"
)

// writeReport emits the report if ReportDirEnv is set.
//
// One run writes two files: the results payload as Cucumber Messages ndjson,
// and the envelope naming and digesting it. The payload is written first so the
// digest in the envelope is over bytes that exist.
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

	if err := os.MkdirAll(dir, 0o755); err != nil {
		r.t.Errorf("tck [%s]: could not create the report directory %s: %v", r.cfg.Name, dir, err)
		return
	}

	base := reportBaseName(r.cfg.Name)
	location := base + ".ndjson"

	resultsPath := filepath.Join(dir, location)
	if err := os.WriteFile(resultsPath, results, 0o644); err != nil {
		r.t.Errorf("tck [%s]: could not write the results payload to %s: %v",
			r.cfg.Name, resultsPath, err)
		return
	}

	sum := sha256.Sum256(results)
	report := r.buildReport(location, "sha256:"+hex.EncodeToString(sum[:]), conformance, own)

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		r.t.Errorf("tck [%s]: could not encode the conformance report: %v", r.cfg.Name, err)
		return
	}
	data = append(data, '\n')

	path := filepath.Join(dir, base+".json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		r.t.Errorf("tck [%s]: could not write the conformance report to %s: %v",
			r.cfg.Name, path, err)
		return
	}

	r.t.Logf("tck [%s]: conformance report written to %s, results to %s",
		r.cfg.Name, path, resultsPath)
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

// sdkVersion reports the go-sdk version this binary was built against.
//
// Read from the build info rather than declared, because a declared version is
// a second place to be wrong: the report would keep claiming 1.14.0 after a
// dependency bump moved the actual code underneath it.
func sdkVersion() string {
	return moduleVersion(goSDKModule)
}

func tckVersion() string {
	return moduleVersion(tckModule)
}

func moduleVersion(path string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	if info.Main.Path == path && info.Main.Version != "" {
		return info.Main.Version
	}
	for _, dep := range info.Deps {
		if dep == nil || dep.Path != path {
			continue
		}
		// A replace directive means the code being run is not the version the
		// requirement names, and saying so is more useful than either version
		// alone.
		if dep.Replace != nil && dep.Replace.Version != "" {
			return dep.Replace.Version
		}
		if dep.Version != "" {
			return dep.Version
		}
	}
	return "unknown"
}

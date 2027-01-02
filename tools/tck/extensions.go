package tck

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

// Extensions are explicit configuration rather than discovered by convention,
// because Go has no runtime scanning: a step definition is a function that has
// to be called, and a feature file has to be named. The goal is that it stays
// small — two fields, and no test infrastructure of the adopter's own.
//
// See tck.WithFeatures and tck.WithSteps.

// checkStepDefinitions registers the adopter's steps once, and reports one that
// cannot be registered: godog panics on a bad expression or handler.
func checkStepDefinitions(register func(*godog.ScenarioContext)) (err error) {
	godog.TestSuite{
		Name: "step definition check",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			defer func() {
				if broken := recover(); broken != nil {
					err = fmt.Errorf("tck.WithSteps: a step definition cannot be registered: %v", broken)
				}
			}()
			register(sc)
		},
		Options: &godog.Options{
			Format: "progress",
			Output: io.Discard,
			// A scenario without steps: godog runs none of the hooks for it.
			FeatureContents: []godog.Feature{{
				Name:     "check.feature",
				Contents: []byte("Feature: check\n  Scenario: nothing\n"),
			}},
		},
	}.Run()
	return err
}

// ClientFromContext returns the OpenFeature client for the provider under test,
// for use from a step definition registered through tck.WithSteps.
//
// This is the seam that makes an extension step worth running inside the TCK
// rather than beside it. The provider is registered under a suite-scoped domain
// the adopter never sees, so without this an extension step would end up
// registering a second provider of its own.
//
// It reports an error before the scenario has registered a provider, which in
// the canonical vocabulary means before a "Given a stable provider" step. Put
// one in a Background, as the canonical features do.
func ClientFromContext(ctx context.Context) (*openfeature.Client, error) {
	state, err := stateFrom(ctx)
	if err != nil {
		return nil, err
	}
	return state.requireClient()
}

// extensionsRoot is the path prefix an adopter's feature files appear under
// while the suite runs.
//
// It partitions the URI space: everything the run executed under gherkin/ is
// canonical, everything under extensions/ is not. The coverage check and a
// reader of the results both key on that partition, so it is a contract rather
// than a detail.
const extensionsRoot = "extensions"

// featureSet is what godog is pointed at: one filesystem and the paths within
// it to parse.
type featureSet struct {
	fsys  fs.FS
	paths []string
}

// canonicalFeatures is the canonical scenarios, the embedded assets.
func canonicalFeatures() featureSet {
	return featureSet{fsys: assets, paths: []string{featuresPath}}
}

// extensionFeatures is the adopter's feature files, mounted under
// extensionsRoot.
//
// The two sets run apart, so that nothing of the adopter's reaches a canonical
// scenario: not a step definition that matches canonical wording, not a hook,
// and not a file that fails to parse.
func (c *config) extensionFeatures() (featureSet, error) {
	found, err := countFeatureFiles(c.ExtensionFeatures)
	if err != nil {
		return featureSet{}, fmt.Errorf("ExtensionFeatures could not be read: %w", err)
	}
	if found == 0 {
		return featureSet{}, errors.New(
			"ExtensionFeatures contains no .feature file: a filesystem that turns out to be empty " +
				"is the way extension wiring fails silently, so it is refused. Check the directory " +
				"passed to os.DirFS, or leave the field unset")
	}

	return featureSet{
		fsys:  mountFS{prefix: extensionsRoot, fsys: c.ExtensionFeatures},
		paths: []string{extensionsRoot},
	}, nil
}

// countFeatureFiles reports how many .feature files a filesystem holds.
func countFeatureFiles(fsys fs.FS) (int, error) {
	count := 0
	err := fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(name, ".feature") {
			count++
		}
		return nil
	})
	return count, err
}

// mountFS presents a filesystem under a path prefix, which is what puts an
// adopter's feature files under extensions/ in the results.
//
// Only the operations godog performs are implemented, which is Open on a path
// under the prefix plus the ReadDir and Stat that fs.WalkDir needs. There is no
// synthetic root directory: nothing walks from ".", because the path handed to
// godog is the prefix itself.
type mountFS struct {
	prefix string
	fsys   fs.FS
}

// resolve maps a mounted path onto the path that serves it.
func (m mountFS) resolve(name string) (string, error) {
	if !fs.ValidPath(name) {
		return "", fs.ErrInvalid
	}
	if name == m.prefix {
		return ".", nil
	}
	if rest, ok := strings.CutPrefix(name, m.prefix+"/"); ok {
		return rest, nil
	}
	return "", fs.ErrNotExist
}

func (m mountFS) Open(name string) (fs.File, error) {
	target, err := m.resolve(name)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	return m.fsys.Open(target)
}

func (m mountFS) ReadDir(name string) ([]fs.DirEntry, error) {
	target, err := m.resolve(name)
	if err != nil {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: err}
	}
	return fs.ReadDir(m.fsys, target)
}

func (m mountFS) Stat(name string) (fs.FileInfo, error) {
	target, err := m.resolve(name)
	if err != nil {
		return nil, &fs.PathError{Op: "stat", Path: name, Err: err}
	}
	return fs.Stat(m.fsys, target)
}

// isCanonicalFeature reports whether a feature URI from the run is one of the
// canonical assets rather than an adopter's extension.
//
// The URI is the path godog parsed the file from, so this is the partition
// established by canonicalFeatures and extensionFeatures and nothing more
// subtle.
func isCanonicalFeature(uri string) bool {
	return strings.HasPrefix(uri, featuresPath+"/")
}

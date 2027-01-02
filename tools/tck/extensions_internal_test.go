package tck

import (
	"embed"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// The extension mechanism is two options and one mounted filesystem. These tests
// pin the filesystem, because godog reaches it through an interface that only
// forwards Open — see storage.FS — so a missing method is a runtime failure
// deep inside the parser rather than a compile error here.

func extensionFixture() fs.FS {
	return fstest.MapFS{
		"vendor.feature":        &fstest.MapFile{Data: []byte("Feature: vendor\n")},
		"nested/more.feature":   &fstest.MapFile{Data: []byte("Feature: nested\n")},
		"notes.md":              &fstest.MapFile{Data: []byte("not a feature\n")},
		"nested/also-notes.txt": &fstest.MapFile{Data: []byte("nor this\n")},
	}
}

func TestTheCanonicalSetIsTheEmbeddedAssetsUnchanged(t *testing.T) {
	set := canonicalFeatures()

	if len(set.paths) != 1 || set.paths[0] != featuresPath {
		t.Errorf("paths = %v, want exactly [%s]", set.paths, featuresPath)
	}
	// Identity, not merely equivalence: handing godog the embedded assets
	// themselves is what makes "nothing of the adopter's is in there" a
	// property of the code rather than of a test.
	got, ok := set.fsys.(embed.FS)
	if !ok || got != assets {
		t.Errorf("the canonical run is handed a %T rather than the embedded assets", set.fsys)
	}
}

func TestExtensionFeaturesAreMountedUnderTheirOwnPrefix(t *testing.T) {
	set, err := newConfig([]Option{WithFeatures(extensionFixture())}).extensionFeatures()
	if err != nil {
		t.Fatalf("extensionFeatures: %v", err)
	}
	if len(set.paths) != 1 || set.paths[0] != extensionsRoot {
		t.Fatalf("paths = %v, want [%s]", set.paths, extensionsRoot)
	}

	walked := map[string]bool{}
	err = fs.WalkDir(set.fsys, extensionsRoot, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			walked[name] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", extensionsRoot, err)
	}
	for _, want := range []string{extensionsRoot + "/vendor.feature", extensionsRoot + "/nested/more.feature"} {
		if !walked[want] {
			t.Errorf("%s is not reachable through the mount; walked %v", want, keys(walked))
		}
	}

	data, err := fs.ReadFile(set.fsys, extensionsRoot+"/vendor.feature")
	if err != nil {
		t.Fatalf("reading an extension feature: %v", err)
	}
	if !strings.Contains(string(data), "Feature: vendor") {
		t.Errorf("the mount served %q for the extension feature", data)
	}
}

// TestTheMountIsUsableThroughOpenAlone is the property godog actually depends
// on: it wraps the filesystem in a type that forwards Open and nothing else, so
// fs.WalkDir has to work through the directory handles Open returns.
func TestTheMountIsUsableThroughOpenAlone(t *testing.T) {
	set, err := newConfig([]Option{WithFeatures(extensionFixture())}).extensionFeatures()
	if err != nil {
		t.Fatalf("extensionFeatures: %v", err)
	}

	opener := openOnlyFS{set.fsys}

	found := 0
	if err := fs.WalkDir(opener, extensionsRoot, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(name, ".feature") {
			found++
		}
		return nil
	}); err != nil {
		t.Fatalf("walking the mount through Open alone: %v", err)
	}
	if found != 2 {
		t.Errorf("found %d extension features through Open alone, want 2", found)
	}
}

// openOnlyFS hides every optional filesystem interface, the way godog's
// storage.FS wrapper does.
type openOnlyFS struct{ inner fs.FS }

func (o openOnlyFS) Open(name string) (fs.File, error) { return o.inner.Open(name) }

func TestExtensionFilesystemWithoutFeaturesIsRefused(t *testing.T) {
	_, err := newConfig([]Option{WithFeatures(fstest.MapFS{
		"README.md": &fstest.MapFile{Data: []byte("nothing to run\n")},
	})}).extensionFeatures()

	if err == nil {
		t.Fatal("an extension filesystem holding no .feature file was accepted")
	}
	if !strings.Contains(err.Error(), "no .feature file") {
		t.Errorf("the error does not say what is wrong with the filesystem: %v", err)
	}
}

// TestCanonicalAndExtensionURIsArePartitioned pins the fact a consumer of a
// report relies on.
func TestCanonicalAndExtensionURIsArePartitioned(t *testing.T) {
	found := 0
	err := fs.WalkDir(assets, featuresPath, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(name, ".feature") {
			return nil
		}
		found++
		if !isCanonicalFeature(name) {
			t.Errorf("the canonical feature %s is not recognised as canonical", name)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking the embedded assets: %v", err)
	}
	if found == 0 {
		t.Fatal("the embedded assets hold no feature file")
	}
	if isCanonicalFeature(extensionsRoot + "/vendor.feature") {
		t.Error("an extension feature is recognised as canonical")
	}
}

// TestAnExtensionCannotReachTheCanonicalPrefix is the shadowing constraint at
// the level it is enforced.
//
// The canonical run is handed the embedded assets alone, and the adopter's
// files are reachable only under extensions/ — not even a filesystem
// deliberately shaped to look like the embedded assets reaches the canonical
// prefix.
func TestAnExtensionCannotReachTheCanonicalPrefix(t *testing.T) {
	// An extension filesystem doing its worst: the canonical layout, verbatim,
	// with different contents.
	hostile := fstest.MapFS{
		"evaluation.feature": &fstest.MapFile{Data: []byte("Feature: not the canonical one\n")},
		featuresPath + "/evaluation.feature": &fstest.MapFile{
			Data: []byte("Feature: not the canonical one either\n"),
		},
	}

	set, err := newConfig([]Option{WithFeatures(hostile)}).extensionFeatures()
	if err != nil {
		t.Fatalf("extensionFeatures: %v", err)
	}
	if _, err := fs.ReadFile(set.fsys, featuresPath+"/evaluation.feature"); err == nil {
		t.Error("an adopter's file is reachable under the canonical prefix")
	}
	if _, err := fs.ReadFile(set.fsys, extensionsRoot+"/evaluation.feature"); err != nil {
		t.Errorf("the adopter's file is not reachable under its own prefix: %v", err)
	}
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

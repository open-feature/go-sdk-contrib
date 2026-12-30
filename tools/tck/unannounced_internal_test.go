package tck

import (
	"io"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/cucumber/godog"
	messages "github.com/cucumber/messages/go/v34"
)

// Scenarios a tag filter keeps from godog are in the stream all the same, a file
// the filter empties included: what was left out has to be visible. The filter
// is godog's own here, so that the stream is tested against it whatever the
// suite does with its exclusions.
func TestTheStreamHoldsWhatATagFilterKeptFromGodog(t *testing.T) {
	partly := &fstest.MapFile{Data: []byte("Feature: partly\n" +
		"  Scenario: kept\n    Given a step\n" +
		"  @parked\n  Scenario: parked\n    Given a step nobody defined\n")}
	wholly := &fstest.MapFile{Data: []byte("@parked\nFeature: wholly\n" +
		"  Scenario: gone\n    Given a step nobody defined\n")}

	for name, tc := range map[string]struct {
		files   fstest.MapFS
		skipped []string
	}{
		"some of the scenarios": {fstest.MapFS{"partly.feature": partly, "wholly.feature": wholly}, []string{"parked", "gone"}},
		"every scenario":        {fstest.MapFS{"wholly.feature": wholly}, []string{"gone"}},
	} {
		t.Run(name, func(t *testing.T) {
			set := featureSet{fsys: tc.files, paths: []string{"."}}
			parsed, err := parsedFeaturesOf(set)
			if err != nil {
				t.Fatal(err)
			}
			buf := &lockedBuffer{}
			registerMessagesFormatter()
			if !installMessagesSink(t.Name(), &messagesSink{
				out:    buf,
				parsed: func() []parsedFeature { return parsed },
				leftOut: func(p *messages.Pickle) (string, bool) {
					return "parked by a tag", slices.ContainsFunc(p.Tags, func(tag *messages.PickleTag) bool {
						return tag.Name == "@parked"
					})
				},
			}) {
				t.Fatal("the sink name is taken")
			}
			defer removeMessagesSink(t.Name())

			godog.TestSuite{
				Name:                t.Name(),
				ScenarioInitializer: func(sc *godog.ScenarioContext) { sc.Step(`^a step$`, func() {}) },
				Options: &godog.Options{
					FS: set.fsys, Paths: set.paths, Tags: "~@parked", Strict: true,
					Format: messagesFormatterName, Output: io.Discard,
				},
			}.Run()

			stream := parseStream(t, buf.bytes())
			documents := map[string]*messages.GherkinDocument{}
			pickles := map[string]*messages.Pickle{}
			for _, envelope := range envelopesOf(t, buf.bytes()) {
				switch {
				case envelope.GherkinDocument != nil:
					documents[envelope.GherkinDocument.Uri] = envelope.GherkinDocument
				case envelope.Pickle != nil:
					if pickles[envelope.Pickle.Id] != nil {
						t.Errorf("the pickle id %s is used twice", envelope.Pickle.Id)
					}
					pickles[envelope.Pickle.Id] = envelope.Pickle
				}
			}

			var skipped []string
			for id, pickle := range pickles {
				document := documents[pickle.Uri]
				if document == nil || stream.sources[pickle.Uri] == "" {
					t.Errorf("%q has no source or document in the stream", pickle.Name)
					continue
				}
				// The pickle refers to its own document's scenario.
				if !slices.ContainsFunc(document.Feature.Children, func(child *messages.FeatureChild) bool {
					return child.Scenario != nil && child.Scenario.Id == pickle.AstNodeIds[0] &&
						child.Scenario.Name == pickle.Name
				}) {
					t.Errorf("%q refers to the node %v, which is not its scenario", pickle.Name, pickle.AstNodeIds)
				}
				if stream.worst(id) == messages.TestStepResultStatus_SKIPPED {
					skipped = append(skipped, pickle.Name)
					if stream.message(id) != "parked by a tag" {
						t.Errorf("%q is skipped with the reason %q", pickle.Name, stream.message(id))
					}
				}
			}
			slices.Sort(skipped)
			slices.Sort(tc.skipped)
			if !slices.Equal(skipped, tc.skipped) {
				t.Errorf("skipped: %v, want %v", skipped, tc.skipped)
			}
		})
	}
}

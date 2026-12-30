package tck

import (
	"bytes"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// The schema a report has to satisfy, copied unchanged from open-feature/spec at
// 9e9658cb (spec#425), path
// specification/assets/provider-tck/report/conformance-report.schema.json.
//
// Vendored because no release of the assets module holds it yet: v0.1.0, which
// go.mod pins, has no report directory. Once one does, read it from the module
// and delete the copy.
const reportSchemaFile = "testdata/conformance-report.schema.json"

// validateReport fails the test unless data is a report the schema accepts.
func validateReport(t *testing.T, data []byte) {
	t.Helper()
	if err := checkReport(t, data); err != nil {
		t.Errorf("the report does not validate against the schema: %v\n%s", err, data)
	}
}

func checkReport(t *testing.T, data []byte) error {
	t.Helper()

	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	schema, err := compiler.Compile(reportSchemaFile)
	if err != nil {
		t.Fatalf("reading the schema: %v", err)
	}
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("the report is not JSON: %v", err)
	}
	return schema.Validate(document)
}

// Guards the guard: a validator that accepted anything would pass every report.
func TestTheSchemaRejectsAReportThatBreaksIt(t *testing.T) {
	output, dir, _ := reportedRun(t, "TestHelperPassingSuite")
	_, valid := helperReport(t, dir, output)

	for name, broken := range map[string][2]string{
		"no result":              {`"conformance"`, `"konformance"`},
		"an abbreviated version": {`"specRevision": "` + SpecRevision, `"specRevision": "v0.1.0`},
		"an unknown result":      {`"conformance": "passed"`, `"conformance": "partial"`},
	} {
		data := strings.Replace(valid, broken[0], broken[1], 1)
		if data == valid {
			t.Fatalf("%s: the report holds no %s:\n%s", name, broken[0], valid)
		}
		if err := checkReport(t, []byte(data)); err == nil {
			t.Errorf("%s: the schema accepts it", name)
		}
	}
}

// The schema's condition on deviations has to look at the field that holds the
// result: an entry naming a failing scenario and a passed run cannot both be.
func TestTheSchemaRefusesAPassedRunWithAFailingScenarioDeviation(t *testing.T) {
	output, dir, _ := reportedRun(t, "TestHelperDeviationForAFailingScenarioSuite")
	_, valid := helperReport(t, dir, output)

	data := strings.Replace(valid, `"conformance": "failed"`, `"conformance": "passed"`, 1)
	if data == valid || !strings.Contains(data, `"scenario"`) {
		t.Fatalf("the report holds no failed run with a scenario deviation:\n%s", valid)
	}
	if err := checkReport(t, []byte(data)); err == nil {
		t.Errorf("the schema accepts it:\n%s", data)
	}
}

package tck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The README is what somebody writing an adoption copies from, so every tck.X
// it mentions has to be something this package exports.
func TestTheReadmeNamesOnlyWhatExists(t *testing.T) {
	exported := exportedNames(t)

	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	mentions := regexp.MustCompile(`\btck\.([A-Z][A-Za-z0-9]*)`).FindAllStringSubmatch(string(readme), -1)
	if len(mentions) == 0 {
		t.Fatal("the README mentions no tck name at all; this test can no longer read it")
	}

	missing := map[string]bool{}
	for _, mention := range mentions {
		if name := mention[1]; !exported[name] && !missing[name] {
			missing[name] = true
			t.Errorf("README.md mentions tck.%s, which the package does not export", name)
		}
	}
}

// exportedNames is every exported package-level name of this package.
func exportedNames(t *testing.T) map[string]bool {
	t.Helper()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil && decl.Name.IsExported() {
					names[decl.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						names[spec.Name.Name] = spec.Name.IsExported()
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							names[name.Name] = name.IsExported()
						}
					}
				}
			}
		}
	}
	return names
}

// A claim list copied from the README has to be one the suite accepts.
func TestTheReadmeClaimsAreTestable(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	byName := capabilityConstants(t)

	lists := regexp.MustCompile(`tck\.WithCapabilities\(([^)]*)\)`).FindAllStringSubmatch(string(readme), -1)
	checked := 0
	for _, list := range lists {
		var claims []Capability
		for _, m := range regexp.MustCompile(`tck\.([A-Z][A-Za-z]*)`).FindAllStringSubmatch(list[1], -1) {
			c, ok := byName[m[1]]
			if !ok {
				t.Errorf("README.md claims tck.%s, which is no declarable capability", m[1])
				continue
			}
			claims = append(claims, c)
		}
		if len(claims) == 0 {
			continue
		}
		checked++
		set, err := newCapabilitySet(claims)
		if err != nil {
			t.Fatal(err)
		}
		if err := checkClaimsAreTestable(set); err != nil {
			t.Errorf("README.md shows claims the suite refuses:\n%v", err)
		}
	}
	if checked == 0 {
		t.Fatal("found no claim list in the README; this test can no longer read it")
	}
}

// capabilityConstants maps the Go name of each Capability constant to its value,
// read from the source so that a new one needs no change here.
func capabilityConstants(t *testing.T) map[string]Capability {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "capability.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	constants := map[string]Capability{}
	for _, decl := range file.Decls {
		decl, ok := decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.CONST {
			continue
		}
		for _, spec := range decl.Specs {
			spec, ok := spec.(*ast.ValueSpec)
			if !ok || len(spec.Values) != 1 {
				continue
			}
			if literal, ok := spec.Values[0].(*ast.BasicLit); ok {
				value, err := strconv.Unquote(literal.Value)
				if err != nil {
					t.Fatal(err)
				}
				constants[spec.Names[0].Name] = Capability(value)
			}
		}
	}
	return constants
}

// Every example of an adoption, in the README and in doc comments, has to be one
// the suite accepts and runs as shown: its claims testable, and a factory for
// an unavailable provider matched by the claim that uses it.
func TestTheExamplesAreAdoptionsTheSuiteRuns(t *testing.T) {
	examples := map[string]string{}
	found := map[string]int{}
	add := func(source, text string) {
		for _, rest := range strings.Split(text, "tck.Run(")[1:] {
			found[source]++
			examples[fmt.Sprintf("%s example %d", source, found[source])] = uptoClosing(rest)
		}
	}

	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range regexp.MustCompile("(?s)```go\n(.*?)```").FindAllStringSubmatch(string(readme), -1) {
		add("README.md", block[1])
	}
	for _, name := range []string{"doc.go", "run.go", "compose.go", "config.go", "extensions.go"} {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, group := range file.Comments {
			add(name, group.Text())
		}
	}
	if len(examples) < 4 {
		t.Fatalf("found only %d examples; this test can no longer read them", len(examples))
	}

	byName := capabilityConstants(t)
	for source, example := range examples {
		// An example that stops short of its claims says so with "...".
		if strings.Contains(example, "...") {
			continue
		}
		claimed := capabilitySet{}
		if list := regexp.MustCompile(`tck\.WithCapabilities\(([^)]*)\)`).FindStringSubmatch(example); list != nil {
			for _, m := range regexp.MustCompile(`tck\.([A-Z][A-Za-z]*)`).FindAllStringSubmatch(list[1], -1) {
				claimed[byName[m[1]]] = struct{}{}
			}
		}
		if err := checkClaimsAreTestable(claimed); err != nil {
			t.Errorf("%s shows claims the suite refuses:\n%v", source, err)
		}
		if strings.Contains(example, "tck.WithUnavailableProvider(") && !claimed.has(UnavailableInit) {
			t.Errorf("%s gives a provider for the @unavailable scenarios and does not claim "+
				"tck.UnavailableInit, so none of them run", source)
		}
	}
}

// uptoClosing is the arguments of a call, given what follows its opening
// parenthesis.
func uptoClosing(rest string) string {
	depth := 1
	for i, r := range rest {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			return rest[:i]
		}
	}
	return rest
}

// Without -v, go test over a package list discards the output of a package that
// passes, claims and skips included.
func TestTheReadmeCommandsShowTheOutputOfAGreenRun(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	commands := regexp.MustCompile(`(?m)^go test [^\n#]*-tags=tck[^\n#]*`).FindAllString(string(readme), -1)
	if len(commands) == 0 {
		t.Fatal("found no go test command in the README; this test can no longer read it")
	}
	for _, command := range commands {
		if !slices.Contains(strings.Fields(command), "-v") {
			t.Errorf("README.md shows %q, which hides a green run's result without -v", command)
		}
	}
}

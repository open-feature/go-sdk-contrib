package tck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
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

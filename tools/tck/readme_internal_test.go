package tck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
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

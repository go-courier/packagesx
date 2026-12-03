package packagesx

import (
	"testing"

	"golang.org/x/tools/go/packages"
)

// The standard library vendors some x/ packages under IDs prefixed with "vendor/"
// (e.g. vendor/golang.org/x/text/secure/bidirule), while their import path is the
// same as the module copy (golang.org/x/text/secure/bidirule). pkgSet must dedupe by
// package ID; deduping by import path drops one of them depending on map iteration
// order, and a later lookup by ID returns nil.
func TestPkgSetKeepsPackagesSharingImportPath(t *testing.T) {
	vendored := &packages.Package{ID: "vendor/golang.org/x/text/secure/bidirule", PkgPath: "vendor/golang.org/x/text/secure/bidirule"}
	module := &packages.Package{ID: "golang.org/x/text/secure/bidirule", PkgPath: "golang.org/x/text/secure/bidirule"}
	nethttp := &packages.Package{ID: "net/http", PkgPath: "net/http", Imports: map[string]*packages.Package{"golang.org/x/text/secure/bidirule": vendored}}
	app := &packages.Package{ID: "app", PkgPath: "app", Imports: map[string]*packages.Package{"golang.org/x/text/secure/bidirule": module}}
	root := &packages.Package{ID: "root", PkgPath: "root", Imports: map[string]*packages.Package{"app": app, "net/http": nethttp}}

	// map iteration order is random: any single miss is a failure
	for i := 0; i < 200; i++ {
		p := NewPackage(root)
		if p.Pkg("vendor/golang.org/x/text/secure/bidirule") == nil {
			t.Fatalf("run %d: vendored stdlib copy missing", i)
		}
		if p.Pkg("golang.org/x/text/secure/bidirule") == nil {
			t.Fatalf("run %d: module copy missing", i)
		}
	}
}

// AllPackages must not depend on map iteration order: lookups such as PkgOf and
// FileOf return the first match, and callers iterate AllPackages.
func TestAllPackagesOrderIsStable(t *testing.T) {
	a := &packages.Package{ID: "a", PkgPath: "a"}
	b := &packages.Package{ID: "b", PkgPath: "b"}
	c := &packages.Package{ID: "c", PkgPath: "c"}
	root := &packages.Package{ID: "root", PkgPath: "root", Imports: map[string]*packages.Package{"c": c, "a": a, "b": b}}

	want := ""
	for i := 0; i < 100; i++ {
		got := ""
		for _, p := range NewPackage(root).AllPackages {
			got += p.ID + ","
		}
		if i == 0 {
			want = got
			if want != "a,b,c,root," {
				t.Fatalf("AllPackages = %s, want sorted by ID", want)
			}
		} else if got != want {
			t.Fatalf("run %d: AllPackages order changed: %s vs %s", i, got, want)
		}
	}
}

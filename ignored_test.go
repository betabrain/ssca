package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The opt-out of a generator script's refusal (spec ADR-0014): a file behind //go:build ignore,
// which no declared configuration builds, is refused as every unbuilt file is, and an opt-out of
// Ignored names it by its package's import path joined with its name (spec ADR-0014).

func Test_da137vcntw_OptOutOfIgnoredExcusesOneGeneratorScript(t *testing.T) {
	t.Parallel()
	const gen = "//go:build ignore\n\npackage main\n\nvar tables = map[string]int{}\n\nfunc main() { tables[\"x\"] = 1 }\n"
	dir := writeModule(t, map[string]string{
		"go.mod":       "module x\n\ngo 1.27\n",
		"tool/tool.go": "package tool\n",
		"tool/gen.go":  gen,
		"other/a.go":   "package other\n",
		"other/gen.go": gen,
	})
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"refused", []ssca.Option{ssca.Module(dir)}, []string{"/other/gen.go" + unbuilt, "/tool/gen.go" + unbuilt}},
		{"opted out for one file", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.Ignored, "x/tool/gen.go", "generates the tables")}, []string{
			"/other/gen.go" + unbuilt,
		}},
		{"opted out for both", []ssca.Option{
			ssca.Module(dir), ssca.OptOut(ssca.Ignored, "x/tool/gen.go", "generates the tables"), ssca.OptOut(ssca.Ignored, "x/other/gen.go", "generates more"),
		}, []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: two generator scripts behind //go:build ignore, each a package main beside
			// another package, with a package-level var and no doc comment that no rule may read.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_pxstpw8dmz_AnOptOutOfIgnoredIsStaleWithoutTheConstraintOrWhenBuilt(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n", "gen.go": "//go:build ignore\n\npackage m\n",
		"lin.go": "//go:build linux\n\npackage m\n",
	})
	gen := ssca.OptOut(ssca.Ignored, "m/gen.go", "generates")
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"no constraint", []ssca.Option{ssca.Module(dir), ssca.Build("linux/amd64"), gen, ssca.OptOut(ssca.Ignored, "m/a.go", "built")}, []string{
			`OptOut(Ignored, "m/a.go", "built"): stale: Load refuses nothing of Ignored in m/a.go`,
		}},
		{"another constraint", []ssca.Option{ssca.Module(dir), ssca.Build("darwin/arm64"), gen, ssca.OptOut(ssca.Ignored, "m/lin.go", "linux")}, []string{
			`OptOut(Ignored, "m/lin.go", "linux"): stale: Load refuses nothing of Ignored in m/lin.go`,
			"/lin.go" + unbuilt,
		}},
		{"built by a declared configuration", []ssca.Option{ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("linux/amd64", "ignore"), gen}, []string{
			`OptOut(Ignored, "m/gen.go", "generates"): stale: Load refuses nothing of Ignored in m/gen.go`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: a.go, which every configuration builds; gen.go behind //go:build ignore, which
			// a configuration with the tag ignore builds; lin.go behind //go:build linux, which darwin
			// leaves out.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_zd0kk22kre_AnOptOutOfIgnoredNamingNoFileOfTheModuleFailsTheLoad(t *testing.T) {
	t.Parallel()
	// Arrange: tool/gen.go, which the last opt-out names, behind //go:build ignore, and two more
	// scripts in directories the walk does not list, testdata and a nested module.
	const gen = "//go:build ignore\n\npackage main\n"
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n", "tool/tool.go": "package tool\n", "tool/gen.go": gen,
		"testdata/gen.go": gen, "nested/go.mod": "module nested\n\ngo 1.27\n", "nested/n.go": "package nested\n", "nested/gen.go": gen,
	})
	options := []ssca.Option{
		ssca.Module(dir), ssca.OptOut(ssca.Ignored, "m/tool/none.go", "no such file"), ssca.OptOut(ssca.Ignored, "tool/gen.go", "relative"),
		ssca.OptOut(ssca.Ignored, "other/gen.go", "another path"), ssca.OptOut(ssca.Ignored, "m/tool", "a directory"),
		ssca.OptOut(ssca.Ignored, "m/testdata/gen.go", "a fixture"), ssca.OptOut(ssca.Ignored, "m/nested/gen.go", "another module"),
		ssca.OptOut(ssca.Ignored, "m/tool/gen.go", "generates"),
	}

	// Act
	_, err := ssca.Load(options...)

	// Assert
	wantProblems(t, err, []string{
		`OptOut(Ignored, "m/tool/none.go", "no such file"): its scope names no file of the module`,
		`OptOut(Ignored, "tool/gen.go", "relative"): its scope names no file of the module`,
		`OptOut(Ignored, "other/gen.go", "another path"): its scope names no file of the module`,
		`OptOut(Ignored, "m/tool", "a directory"): its scope names a directory, not a file`,
		`OptOut(Ignored, "m/testdata/gen.go", "a fixture"): its scope names a file of no directory the module's walk lists`,
		`OptOut(Ignored, "m/nested/gen.go", "another module"): its scope names a file of no directory the module's walk lists`,
	})
}

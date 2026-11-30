package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The opt-out of an import of unsafe (spec ADR-0020): every import of unsafe is refused, as
// ADR-0012 has it, and an opt-out of Unsafe names the one file whose refusals it leaves out, by its
// package's import path joined with its name, as an opt-out of Ignored does (spec ADR-0014).

func Test_b5kd4pyn9f_OptOutOfUnsafeExcusesOneFile(t *testing.T) {
	t.Parallel()
	const cache = ": declares var x/raw.cache, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]"
	dir := writeModule(t, map[string]string{
		"go.mod":        "module x\n\ngo 1.27\n",
		"raw/a.go":      "package raw\n\nimport \"unsafe\"\n\nvar cache = unsafe.Sizeof(0)\n\n// Size is the size of an int.\nconst Size = unsafe.Sizeof(0)\n",
		"raw/b.go":      "package raw\n\nimport _ \"unsafe\"\n",
		"raw/x_test.go": "package raw_test\n\nimport _ \"unsafe\"\n",
		"other/o.go":    "package other\n\nimport _ \"unsafe\"\n",
	})
	a := ssca.OptOut(ssca.Unsafe, "x/raw/a.go", "reads a buffer the system call fills")
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"refused", []ssca.Option{ssca.Module(dir)}, []string{
			"/other/o.go:3:10" + unsafeUse, "/raw/a.go:3:8" + unsafeUse, "/raw/a.go:5:5" + cache, "/raw/b.go:3:10" + unsafeUse,
			"/raw/x_test.go:3:10" + unsafeUse,
		}},
		{"opted out for one file", []ssca.Option{ssca.Module(dir), a}, []string{
			"/other/o.go:3:10" + unsafeUse, "/raw/a.go:5:5" + cache, "/raw/b.go:3:10" + unsafeUse, "/raw/x_test.go:3:10" + unsafeUse,
		}},
		{"opted out for every file", []ssca.Option{
			ssca.Module(dir), a, ssca.OptOut(ssca.Unsafe, "x/raw/b.go", "b"), ssca.OptOut(ssca.Unsafe, "x/raw/x_test.go", "x"),
			ssca.OptOut(ssca.Unsafe, "x/other/o.go", "o"), ssca.OptOut(ssca.PackageVar, "x/raw.cache", "cache"),
		}, []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: raw/a.go imports unsafe and declares a package-level var; raw/b.go, the
			// external test file raw/x_test.go and other/o.go import it too.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_b5kd4pyn9f_OptOutOfUnsafeExcusesAFileOneConfigurationBuilds(t *testing.T) {
	t.Parallel()
	// Arrange: p_darwin.go, which darwin builds alone, imports unsafe.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "p.go": "package m\n", "p_darwin.go": "package m\n\nimport _ \"unsafe\"\n",
	})
	options := []ssca.Option{
		ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("darwin/arm64"),
		ssca.OptOut(ssca.Unsafe, "m/p_darwin.go", "the process information call of darwin"),
	}

	// Act
	_, err := ssca.Load(options...)

	// Assert
	wantProblemsEndingIn(t, err, []string{})
}

func Test_m51fhbm2qh_AnOptOutOfUnsafeIsStaleWithoutTheImportOrFailsNamingNoFile(t *testing.T) {
	t.Parallel()
	// Arrange: a.go imports no unsafe; raw/r.go, which the last opt-out names, does, and so does a
	// file under testdata, which the walk does not list.
	const raw = "package raw\n\nimport _ \"unsafe\"\n"
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n", "raw/r.go": raw, "testdata/t.go": raw,
	})
	options := []ssca.Option{
		ssca.Module(dir), ssca.OptOut(ssca.Unsafe, "m/a.go", "no import"), ssca.OptOut(ssca.Unsafe, "m/raw/none.go", "no such file"),
		ssca.OptOut(ssca.Unsafe, "raw/r.go", "relative"), ssca.OptOut(ssca.Unsafe, "m/raw", "a directory"),
		ssca.OptOut(ssca.Unsafe, "m/testdata/t.go", "a fixture"), ssca.OptOut(ssca.Unsafe, "m/raw/r.go", "raw"),
	}

	// Act
	_, err := ssca.Load(options...)

	// Assert
	wantProblems(t, err, []string{
		`OptOut(Unsafe, "m/a.go", "no import"): stale: Load refuses nothing of Unsafe in m/a.go`,
		`OptOut(Unsafe, "m/raw/none.go", "no such file"): its scope names no file of the module`,
		`OptOut(Unsafe, "raw/r.go", "relative"): its scope names no file of the module`,
		`OptOut(Unsafe, "m/raw", "a directory"): its scope names a directory, not a file`,
		`OptOut(Unsafe, "m/testdata/t.go", "a fixture"): its scope names a file of no directory the module's walk lists`,
	})
}

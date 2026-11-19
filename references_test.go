package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// NotReference runs on testdata/conditions/references, where references/lib declares the const
// Limit, the struct Config with its fields Port and Host, Outer, which embeds Config, and the
// function Default; in bad, core uses os.Args, Limit, Port, read, written, as a literal's key and
// promoted, time.Duration and Default, and its test file os.Args. Both sides hold a field Port of
// another struct and a local named Args, which are not reported.

// referenced is what each rule forbids.
func referenced() []string {
	return []string{"os.Args", "references/lib.Limit", "references/lib.Config.Port", "time.Duration", "references/lib.Default"}
}

// In references/bad/core/core.go.
const (
	refArgs     = "testdata/conditions/references/bad/core/core.go:12:10: uses os.Args [NotReference]"
	refPortKey  = "testdata/conditions/references/bad/core/core.go:13:18: uses references/lib.Config.Port [NotReference]"
	refLimit    = "testdata/conditions/references/bad/core/core.go:13:24: uses references/lib.Limit [NotReference]"
	refPortInc  = "testdata/conditions/references/bad/core/core.go:14:2: uses references/lib.Config.Port [NotReference]"
	refDuration = "testdata/conditions/references/bad/core/core.go:20:13: uses time.Duration [NotReference]"
	refDurConv  = "testdata/conditions/references/bad/core/core.go:20:36: uses time.Duration [NotReference]"
	refLimit2   = "testdata/conditions/references/bad/core/core.go:20:50: uses references/lib.Limit [NotReference]"
	refPromoted = "testdata/conditions/references/bad/core/core.go:25:6: uses references/lib.Config.Port [NotReference]"
	refDefault  = "testdata/conditions/references/bad/core/core.go:26:9: uses references/lib.Default [NotReference]"
	refTestArgs = "testdata/conditions/references/bad/core/core_test.go:10:14: uses os.Args [NotReference]"
)

func Test_qdxmaxeaa6_PackagesNotReferenceReportsUses(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/references/bad", []string{
			"ssca: " + refArgs, "ssca: " + refPortKey, "ssca: " + refLimit, "ssca: " + refPortInc, "ssca: " + refDuration,
			"ssca: " + refDurConv, "ssca: " + refLimit2, "ssca: " + refPromoted, "ssca: " + refDefault,
		}},
		{"good", "./testdata/conditions/references/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Packages().Must().NotReference(referenced()...).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_qdxmaxeaa6_FilesNotReferenceReportsUses(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/references/bad", []string{
			"ssca: " + refArgs, "ssca: " + refPortKey, "ssca: " + refLimit, "ssca: " + refPortInc, "ssca: " + refDuration,
			"ssca: " + refDurConv, "ssca: " + refLimit2, "ssca: " + refPromoted, "ssca: " + refDefault, "ssca: " + refTestArgs,
		}},
		{"good", "./testdata/conditions/references/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: the test file's use of os.Args is reported too.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Files().Must().NotReference(referenced()...).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_qdxmaxeaa6_FuncsNotReferenceReportsUsesInTheSelectedFunctions(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/references/bad", []string{
			"ssca: " + refDuration, "ssca: " + refDurConv, "ssca: " + refLimit2,
		}},
		{"good", "./testdata/conditions/references/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: Wait alone is selected, its signature and its body; the uses in Args and
			// Later, functions of the same file, are not reported.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Funcs().NameStartsWith("Wait").Must().NotReference(referenced()...).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_qynytrar45_NotReferenceRejectsNamesThatCanNeverMatch(t *testing.T) {
	t.Parallel()
	// Arrange: the first NotReference names each form a use can match; every other one a name no
	// use can match.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/conditions/references/good"))

	// Act
	code.Files().Must().
		NotReference("panic", "os.Args", "math.MaxInt", "time.Duration", "time.Now", "(*strings.Builder).Reset",
			"references/lib.Config.Port", "unsafe.Pointer").
		NotReference("Args").
		NotReference("os.Nope").
		NotReference("references/gone.X").
		NotReference("references/lib.Config.Nope").
		NotReference("references/lib.Outer.Port").
		NotReference("strings.Builder.Reset").
		NotReference("(strings.Builder).Reset").
		NotReference().
		Check(rec)

	// Assert
	const chain = `ssca: Files().Must().NotReference("panic", "os.Args", "math.MaxInt", "time.Duration", "time.Now", "(*strings.Builder).Reset", "references/lib.Config.Port", "unsafe.Pointer").NotReference("Args").NotReference("os.Nope").NotReference("references/gone.X").NotReference("references/lib.Config.Nope").NotReference("references/lib.Outer.Port").NotReference("strings.Builder.Reset").NotReference("(strings.Builder).Reset").NotReference(): `
	wantErrors(t, rec, []string{
		chain + `NotReference("Args"): invalid name "Args": Args is no builtin, and a declaration is named with its package's path`,
		chain + `NotReference("os.Nope"): invalid name "os.Nope": package os declares no Nope`,
		chain + `NotReference("references/gone.X"): invalid name "references/gone.X": no package references/gone in module references`,
		chain + `NotReference("references/lib.Config.Nope"): invalid name "references/lib.Config.Nope": type references/lib.Config has no field or method Nope`,
		chain + `NotReference("references/lib.Outer.Port"): invalid name "references/lib.Outer.Port": a use of it is named "references/lib.Config.Port"`,
		chain + `NotReference("strings.Builder.Reset"): invalid name "strings.Builder.Reset": a use of it is named "(*strings.Builder).Reset"`,
		chain + `NotReference("(strings.Builder).Reset"): invalid name "(strings.Builder).Reset": a use of it is named "(*strings.Builder).Reset"`,
		chain + `NotReference(): no name`,
	})
}

func Test_x1nps6gtwd_FuncsNotCallReportsUsesInTheSelectedFunctions(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/funccalls/bad", []string{
			"ssca: testdata/conditions/funccalls/bad/parse/parse.go:6:3: uses panic [NotCall]",
			"ssca: testdata/conditions/funccalls/bad/parse/parse.go:10:4: uses panic [NotCall]",
		}},
		{"good", "./testdata/conditions/funccalls/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: fail, in the same file, panics on both sides and is not selected.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Funcs().NonTest().NameStartsWith("Must").Must().NotCall("panic").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

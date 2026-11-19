package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The defaults a Load can opt out of (spec ADR-0011), each on a module the test writes: refused
// without an opt-out, and with one excused in its scope alone.

func Test_cyszfsjvbv_LoadRefusesImportsOfPlugin(t *testing.T) {
	t.Parallel()
	const why = " imports plugin, which loads code no rule reads [Plugin]"
	dir := writeModule(t, map[string]string{
		"go.mod":          "module plug\n\ngo 1.27\n",
		"ext/ext.go":      "package ext\n\nimport \"plugin\"\n\n// Open opens a plugin.\nfunc Open() { _, _ = plugin.Open(\"x.so\") }\n",
		"other/other.go":  "package other\n",
		"other/x_test.go": "package other_test\n\nimport (\n\t\"plugin\"\n\t\"testing\"\n)\n\nfunc TestOpen(t *testing.T) {\n" + shaped("\t_ = plugin.Open\n") + "}\n",
	})
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"refused", []ssca.Option{ssca.Module(dir)}, []string{
			"/ext/ext.go:3:8: package plug/ext" + why,
			"/other/x_test.go:4:2: package plug/other" + why,
		}},
		{"opted out for one package", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.Plugin, "plug/ext", "decision of the fixture")}, []string{
			"/other/x_test.go:4:2: package plug/other" + why,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: ext imports plugin in a non-test file, other in an external test file.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_en7p3s9hf5_LoadRefusesImportsOfTheTemplatePackages(t *testing.T) {
	t.Parallel()
	const why = ", whose templates reach methods by name [Templates]"
	dir := writeModule(t, map[string]string{
		"go.mod":       "module tmpl\n\ngo 1.27\n",
		"text/text.go": "package text\n\nimport \"text/template\"\n\n// New makes a template.\nfunc New() *template.Template { return template.New(\"t\") }\n",
		"page/page.go": "package page\n\nimport \"html/template\"\n\n// New makes a template.\nfunc New() *template.Template { return template.New(\"p\") }\n",
	})
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"refused", []ssca.Option{ssca.Module(dir)}, []string{
			"/page/page.go:3:8: package tmpl/page imports html/template" + why,
			"/text/text.go:3:8: package tmpl/text imports text/template" + why,
		}},
		{"opted out for one package", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.Templates, "tmpl/page", "the pages")}, []string{
			"/text/text.go:3:8: package tmpl/text imports text/template" + why,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: text imports text/template, page html/template.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_czw1fbnysc_LoadRefusesFallthrough(t *testing.T) {
	t.Parallel()
	const why = ", which runs the next case without its condition [Fallthrough]"
	dir := writeModule(t, map[string]string{
		"go.mod": "module fall\n\ngo 1.27\n",
		"lex/lex.go": "package lex\n\n// Lexer lexes.\ntype Lexer struct{ n int }\n\n" +
			"func (l *Lexer) next() int {\n\tswitch l.n {\n\tcase 0:\n\t\tl.n++\n\t\tfallthrough\n\tdefault:\n\t\treturn l.n\n\t}\n}\n\n" +
			"// Kind classifies n.\nfunc Kind(n int) int {\n\tswitch n {\n\tcase 1:\n\t\tfallthrough\n\tcase 2:\n\t\treturn 2\n\t}\n\treturn (&Lexer{n: n}).next()\n}\n",
		"lex/lex_test.go": "package lex\n\nfunc helper(n int) int {\n\tswitch n {\n\tcase 0:\n\t\tfallthrough\n\tdefault:\n\t\treturn n\n\t}\n}\n",
	})
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"refused", []ssca.Option{ssca.Module(dir)}, []string{
			"/lex/lex.go:10:3: a fallthrough in fall/lex.Lexer.next" + why,
			"/lex/lex.go:20:3: a fallthrough in fall/lex.Kind" + why,
			"/lex/lex_test.go:6:3: a fallthrough in fall/lex.helper" + why,
		}},
		{"opted out for one method", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.Fallthrough, "fall/lex.Lexer.next", "the lexer's states")}, []string{
			"/lex/lex.go:20:3: a fallthrough in fall/lex.Kind" + why,
			"/lex/lex_test.go:6:3: a fallthrough in fall/lex.helper" + why,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: a method, a function and a test file's helper each fall through.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_fysexy9dqj_LoadRefusesNakedReturns(t *testing.T) {
	t.Parallel()
	const why = ", which hides what it returns [NakedReturn]"
	dir := writeModule(t, map[string]string{
		"go.mod": "module naked\n\ngo 1.27\n",
		"p/p.go": "package p\n\n// Split splits n.\nfunc Split(n int) (a, b int) {\n\ta, b = n/2, n-n/2\n\treturn\n}\n\n" +
			"// Named returns its named results by value.\nfunc Named(n int) (a int) {\n\ta = n\n\treturn a\n}\n\n" +
			"// Bare returns without results.\nfunc Bare() {\n\treturn\n}\n\n" +
			"// Lit returns a literal's results.\nfunc Lit() (n int) {\n\tf := func() (m int) {\n\t\tm = 1\n\t\treturn\n\t}\n\tg := func() {\n\t\treturn\n\t}\n\tg()\n\treturn f()\n}\n",
	})
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"refused", []ssca.Option{ssca.Module(dir)}, []string{
			"/p/p.go:6:2: a naked return in naked/p.Split" + why,
			"/p/p.go:24:3: a naked return in naked/p.Lit" + why,
		}},
		{"opted out for one function", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.NakedReturn, "naked/p.Split", "the split")}, []string{
			"/p/p.go:24:3: a naked return in naked/p.Lit" + why,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: Split and a literal in Lit return their named results bare; Named returns its
			// result by value, Bare and a literal without results return nothing.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_xxw3mvtnx5_LoadRefusesGotoOutsideTests(t *testing.T) {
	t.Parallel()
	const why = ", which jumps where the code's structure does not lead [Goto]"
	dir := writeModule(t, map[string]string{
		"go.mod": "module jump\n\ngo 1.27\n",
		"p/p.go": "package p\n\n// Scan scans.\nfunc Scan(n int) int {\nagain:\n\tif n > 0 {\n\t\tn--\n\t\tgoto again\n\t}\n\treturn n\n}\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc count(n int) int {\nagain:\n\tif n > 0 {\n\t\tn--\n\t\tgoto again\n\t}\n\treturn n\n}\n\n" +
			"func TestScan(t *testing.T) {\n\t// Arrange\n\tn := count(1)\n\n\t// Act\n\tgot := Scan(n)\n\n\t// Assert\n\tif got == 0 {\n\t\tgoto done\n\t}\n\tt.Errorf(\"got %d\", got)\ndone:\n}\n",
	})
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"refused", []ssca.Option{ssca.Module(dir)}, []string{
			"/p/p.go:8:3: a goto in jump/p.Scan" + why,
			"/p/p_test.go:9:3: a goto in jump/p.count" + why,
			"/p/p_test.go:23:3: test TestScan: a goto can jump past the Act or the Assert [Assertion]",
		}},
		{"opted out for one function", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.Goto, "jump/p.Scan", "the scanner's loop")}, []string{
			"/p/p_test.go:9:3: a goto in jump/p.count" + why,
			"/p/p_test.go:23:3: test TestScan: a goto can jump past the Act or the Assert [Assertion]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: Scan and a test file's helper loop by goto; the test's own goto is the test
			// shape's to refuse, and no opt-out excuses it.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_t2vt1ha0gm_AnOptOutWhoseScopeNamesNoPackageFailsTheLoad(t *testing.T) {
	t.Parallel()
	// Arrange: x_test.go, the external test package's, declares init, which the last opt-out names
	// by p_test; the others name a declaration for an import rule, a package of another module and
	// one the module does not hold.
	dir := writeModule(t, map[string]string{
		"go.mod":      "module scopes\n\ngo 1.27\n",
		"p/p.go":      "package p\n",
		"p/x_test.go": "package p_test\n\nfunc init() {}\n",
	})
	options := []ssca.Option{
		ssca.Module(dir), ssca.OptOut(ssca.Plugin, "scopes/p.init", "a declaration"), ssca.OptOut(ssca.Skip, "10kpm/gitsqlite.goEnv", "another module"),
		ssca.OptOut(ssca.PackageVar, "scopes/q.v", "no such package"), ssca.OptOut(ssca.Init, "scopes/p_test.init", "the external tests"),
	}

	// Act
	_, err := ssca.Load(options...)

	// Assert
	wantProblems(t, err, []string{
		`OptOut(Plugin, "scopes/p.init", "a declaration"): its scope names no package of the module`,
		`OptOut(Skip, "10kpm/gitsqlite.goEnv", "another module"): its scope names no package of the module`,
		`OptOut(PackageVar, "scopes/q.v", "no such package"): its scope names no package of the module`,
	})
}

package ssca_test

import (
	"slices"
	"strings"
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The fixed refusals of what could circumvent ssca's rules (spec ADR-0012): each is a problem of
// Load's error, file:line:col: detail [Rule]. A module written to a temporary directory is named
// relative to the test's, so its problems are compared by their ends.

const (
	assembly    = ": assembly, whose code no rule reads [Assembly]"
	otherSource = ": a source go build hands to another tool, whose code no rule reads [OtherSource]"
	linkname    = ": //go:linkname ties a name to code its declaration does not show [Linkname]"
	unsafeUse   = ": imports unsafe, which reaches memory past the types rules read [Unsafe]"
	byName      = ", a call through reflect that no reference shows [ReflectByName]"
)

func Test_f86m9mc7f7_LoadRefusesAssembly(t *testing.T) {
	t.Parallel()
	// Arrange: beside a.go, assembly for amd64, for arm64 by the capital .S and in .sx, each refused
	// whatever the host; one go build ignores by its name, and one in a directory without Go files.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n", "asm_amd64.s": "", "b_arm64.S": "", "c.sx": "", "_ignored.s": "",
		"noasm/only.s": "",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{"/asm_amd64.s:1:1" + assembly, "/b_arm64.S:1:1" + assembly, "/c.sx:1:1" + assembly})
}

func Test_ftyvbftf39_LoadRefusesOtherSourcesGoBuildHandsToAnotherTool(t *testing.T) {
	t.Parallel()
	// Arrange: beside a.go, a file of each extension go build hands to a tool other than the
	// assembler; one go build ignores by its name, and two files that are no source. Each is named after its extension, and .F, which a case-insensitive file system tells from .f
	// by no name, is ff.F.
	files := map[string]string{"go.mod": goMod, "a.go": "package m\n", "ff.F": "", "_ignored.c": "", "notes.txt": "", "data.json": ""}
	for _, ext := range []string{"c", "cc", "cpp", "cxx", "m", "h", "hh", "hpp", "hxx", "f", "for", "f90", "swig", "swigcxx", "syso"} {
		files[ext+"."+ext] = ""
	}
	dir := writeModule(t, files)
	want := []string{
		"/c.c", "/cc.cc", "/cpp.cpp", "/cxx.cxx", "/f.f", "/f90.f90", "/ff.F", "/for.for", "/h.h", "/hh.hh", "/hpp.hpp",
		"/hxx.hxx", "/m.m", "/swig.swig", "/swigcxx.swigcxx", "/syso.syso",
	}
	for i, name := range want {
		want[i] = name + ":1:1" + otherSource
	}

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, want)
}

func Test_ye2tt6sza1_LoadRefusesLinkname(t *testing.T) {
	t.Parallel()
	// Arrange: //go:linkname above a function, after a tab in a test file, alone in an external
	// test file and inside a function body; two comments that only resemble it.
	dir := writeModule(t, map[string]string{
		"go.mod":    "module link\n\ngo 1.27\n",
		"a.go":      "package link\n\n//go:linkname helper link.other\nfunc helper() int { return 1 }\n\n// go:linkname spaced is no directive.\n\n//go:linknamed neither.\n",
		"b.go":      "package link\n\nfunc g() {\n\t//go:linkname inner link.x\n}\n",
		"a_test.go": "package link\n\nfunc lt() int { return 2 }\n\n//go:linkname\tlt link.lt2\n",
		"x_test.go": "package link_test\n\n//go:linkname\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{"/a.go:3:1" + linkname, "/a_test.go:5:1" + linkname, "/b.go:4:2" + linkname, "/x_test.go:3:1" + linkname})
}

func Test_y3j1pdkqky_LoadRefusesImportsOfUnsafe(t *testing.T) {
	t.Parallel()
	// Arrange: unsafe imported by name, blank, renamed, by a dot in a test file and blank in an
	// external test file; a.go also holds a type error.
	dir := writeModule(t, map[string]string{
		"go.mod":    "module raw\n\ngo 1.27\n",
		"a.go":      "package raw\n\nimport \"unsafe\"\n\n// Size is the size of an int.\nconst Size = unsafe.Sizeof(0)\n\nvar broken int = \"s\"\n",
		"b.go":      "package raw\n\nimport _ \"unsafe\"\n",
		"c.go":      "package raw\n\nimport u \"unsafe\"\n\n// Align is an int's alignment.\nconst Align = u.Alignof(0)\n",
		"a_test.go": "package raw\n\nimport (\n\t. \"unsafe\"\n)\n\nconst offset = Sizeof(1)\n",
		"x_test.go": "package raw_test\n\nimport _ \"unsafe\"\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/a.go:3:8" + unsafeUse, "/a.go:8:18: " + notInt, "/a_test.go:4:4" + unsafeUse, "/b.go:3:10" + unsafeUse,
		"/c.go:3:10" + unsafeUse, "/x_test.go:3:10" + unsafeUse,
	})
}

func Test_qp1kcft03e_LoadRefusesCallsThroughReflectByName(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/reflect reaches methods through reflect by name: chained, as a method
	// expression and a method value, through reflect.Type, promoted from an embedded reflect.Value,
	// under an alias and in a test file; and it uses reflect in ways that reach nothing by name.
	const (
		value = "testdata/load/reflect/"
		use   = ": uses (reflect."
	)

	// Act
	_, err := ssca.Load(ssca.Module("testdata/load/reflect"))

	// Assert
	want := []string{
		value + "a.go:25:4" + use + "Value).MethodByName" + byName,
		value + "a.go:25:24" + use + "Value).Call" + byName,
		value + "a.go:31:24" + use + "Value).Call" + byName,
		value + "a.go:32:13" + use + "Value).CallSlice" + byName,
		value + "a.go:33:16" + use + "Type).MethodByName" + byName,
		value + "a.go:34:30" + use + "Value).Method" + byName,
		value + "a.go:34:43" + use + "Type).Method" + byName,
		value + "a.go:34:56" + use + "Value).Call" + byName,
		value + "a_test.go:5:57" + use + "Value).Method" + byName,
		value + "a_test.go:5:67" + use + "Value).Call" + byName,
		value + "b.go:6:46" + use + "Value).Method" + byName,
	}
	if problems := problemsOf(err); !slices.Equal(problems, want) {
		t.Errorf("Load: %v\nwant the problems:\n%s", err, strings.Join(want, "\n"))
	}
}

func Test_x6ht18wjq4_LoadRefusesInterfaceMethodsAReflectValueCanStandBehind(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/reflectiface calls through an interface with (reflect.Value).Call's
	// name and signature, directly and as an embedded interface's, through a constraint with
	// (reflect.Type).MethodByName's, and, in an external test file, through one with
	// (reflect.Value).CallSlice's; and through a Method of another signature.
	const iface = "testdata/load/reflectiface/"

	// Act
	_, err := ssca.Load(ssca.Module("testdata/load/reflectiface"))

	// Assert
	want := []string{
		iface + "a.go:23:4: uses (reflectiface.Caller).Call, which (reflect.Value).Call can stand behind" + byName,
		iface + "a.go:24:4: uses (reflectiface.Caller).Call, which (reflect.Value).Call can stand behind" + byName,
		iface + "a.go:32:13: uses (interface).MethodByName, which (reflect.Type).MethodByName can stand behind" + byName,
		iface + "x_test.go:9:50: uses (reflectiface_test.slicer).CallSlice, which (reflect.Value).CallSlice can stand behind" + byName,
	}
	if problems := problemsOf(err); !slices.Equal(problems, want) {
		t.Errorf("Load: %v\nwant the problems:\n%s", err, strings.Join(want, "\n"))
	}
}

func Test_dcpzzyadjg_LoadListsARefusalOnceNamingNoConfiguration(t *testing.T) {
	t.Parallel()
	// Arrange: a.go, which both configurations read, imports unsafe; x_linux.go, which linux alone
	// builds, holds a type error.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n\nimport _ \"unsafe\"\n", "x_linux.go": "package m\n\nvar broken int = \"s\"\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("darwin/arm64"))

	// Assert
	wantProblemsEndingIn(t, err, []string{"/a.go:3:10" + unsafeUse, "/x_linux.go:3:18: " + notInt + " (in linux/amd64)"})
}

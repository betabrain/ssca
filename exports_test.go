package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

func Test_ta0apbnrv8_ExportExactlyPinsTopLevelNames(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"bad", []ssca.Option{ssca.Module("./testdata/conditions/exports/bad"), ssca.OptOut(ssca.PackageVar, "exports/api.Count", "the fixture's var")}, []string{
			"ssca: testdata/conditions/exports/bad/api/api.go:2:1: package api: does not export ErrClosed, which is listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:2:1: package api: does not export High, which is listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:12:2: package api: exports Extra, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:16:5: package api: exports Count, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:22:6: package api: exports Close, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:28:6: package api: exports Unlisted, which is not listed [ExportExactly]",
		}},
		{"good", []ssca.Option{ssca.Module("./testdata/conditions/exports/good")}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, tc.options...)

			// Act
			code.Packages().Must().ExportExactly("Version", "Low", "High", "ErrClosed", "Open", "Store").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_whwkmcz2wp_ExportExactlyPinsDeclaredMembersOfExportedTypes(t *testing.T) {
	t.Parallel()
	// The members fixture embeds exported types alone: Base, the generic List and Pair, and
	// fmt.Stringer, whose members are pinned where they are declared.
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/members/bad", []string{
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export Box.Grow, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export Box.Lid, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export List.Items, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:18:2: package shape: exports Box.Color, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:28:15: package shape: exports Box.Shrink, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:36:2: package shape: exports Shape.Perimeter, which is not listed [ExportExactly]",
		}},
		{"good", "./testdata/conditions/members/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Packages().Must().ExportExactly(
				"Base", "Base.ID",
				"Box", "Box.Base", "Box.Lid", "Box.Width", "Box.Height", "Box.Area", "Box.Grow",
				"Lid",
				"Shape", "Shape.Area",
				"List", "List.Items", "List.Len",
				"Wrapped",
				"Pair", "Holder", "Holder.List", "Holder.Pair", "Holder.Stringer",
			).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_whwkmcz2wp_ExportExactlyNamesDeclaredMethodsOfEveryReceiverForm(t *testing.T) {
	t.Parallel()
	// Arrange: receivers in parentheses, which gofmt would remove from a fixture, and of a type with
	// two type parameters.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module forms\n\ngo 1.27\n",
		"forms.go": "package forms\n\n// T is a type.\ntype T struct{}\n\n// M has a receiver in parentheses.\n" +
			"func (t (*T)) M() {}\n\n// Pair has two type parameters.\ntype Pair[K comparable, V any] struct{}\n\n" +
			"// Swap has a receiver with two type arguments.\nfunc (p Pair[K, V]) Swap() {}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().ExportExactly("T", "T.M", "Pair", "Pair.Swap").Check(rec)

	// Assert
	wantErrors(t, rec, nil)
}

func Test_sye6227b7j_ExportExactlyPinsMembersPromotedFromUnexportedTypes(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/promoted's Box embeds inner, which embeds deep, beside *other and the
	// exported Base; Shape embeds the unexported interface sizer. The list names what each type
	// declares itself but Box's Label, which shadows inner's and is reported once.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/promoted"))

	// Act
	code.Packages().Must().ExportExactly("Base", "Base.ID", "Base.Level", "Box", "Box.Base", "Shape", "Shape.Area").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/promoted/promoted.go:45:2: package promoted: exports Box.Depth, which is not listed [ExportExactly]",
		"ssca: testdata/promoted/promoted.go:45:2: package promoted: exports Box.Dig, which is not listed [ExportExactly]",
		"ssca: testdata/promoted/promoted.go:45:2: package promoted: exports Box.Hello, which is not listed [ExportExactly]",
		"ssca: testdata/promoted/promoted.go:45:2: package promoted: exports Box.Name, which is not listed [ExportExactly]",
		"ssca: testdata/promoted/promoted.go:49:2: package promoted: exports Box.Label, which is not listed [ExportExactly]",
		"ssca: testdata/promoted/promoted.go:55:2: package promoted: exports Shape.Size, which is not listed [ExportExactly]",
	})
}

func Test_t65bw5fef2_ExportExactlyPinsMethodsOfEmbeddedUnexportedInterfaces(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/promotediface's S embeds the unexported interface impl, which declares Do
	// and embeds io.Closer, and U embeds it through inner. The list names the two types alone.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/promotediface"))

	// Act
	code.Packages().Must().ExportExactly("S", "U").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/promotediface/promotediface.go:17:2: package promotediface: exports S.Do, which is not listed [ExportExactly]",
		"ssca: testdata/promotediface/promotediface.go:27:2: package promotediface: exports U.Do, which is not listed [ExportExactly]",
	})
}

func Test_s2bjjr9gck_ExportExactlyPinsMembersOfReachedUnexportedTypes(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/reached's New returns *impl, whose exported field has the type part; the
	// exported Var holds *kept in a map of slices; Held reaches arg as a type argument, Lanes lane
	// through a channel of arrays, Getter got through an interface, the alias Exposed aliased, and
	// Wrap wrapper, which gains mixin's method; nothing exported reaches unseen. Keyed reaches key as
	// its map's key, and Outer hidden through the method it gains from the unexported inner. The
	// vars are opted out of PackageVar.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/reached"), ssca.OptOut(ssca.PackageVar, "reached.Var", "the fixture's var"),
		ssca.OptOut(ssca.PackageVar, "reached.Held", "the fixture's var"), ssca.OptOut(ssca.PackageVar, "reached.Lanes", "the fixture's var"))

	// Act
	code.Packages().Must().ExportExactly("New", "Var", "impl.Do", "part.Value", "Holder", "Holder.Item", "Held",
		"Lanes", "Getter", "Exposed", "Wrap", "Keyed", "Outer", "Outer.Get").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/reached/reached.go:10:2: package reached: exports impl.Field, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:33:13: package reached: exports kept.Keep, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:58:12: package reached: exports arg.Arg, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:67:13: package reached: exports lane.Lane, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:76:12: package reached: exports got.Got, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:85:16: package reached: exports aliased.Aliased, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:92:2: package reached: exports wrapper.Mix, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:105:18: package reached: exports key.K, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:116:21: package reached: exports hidden.H, which is not listed [ExportExactly]",
	})
}

func Test_mz9m3gbtr3_ExportExactlyReadsThePackageWithoutItsTestFiles(t *testing.T) {
	t.Parallel()
	// Arrange: export_test.go declares methods on the package's types: Peek, whose result is the
	// unexported hidden; Debug on the unexported inner that Pub embeds; and Name on Pub, which would
	// shadow the Name Pub gains from inner.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module testonly\n\ngo 1.27\n",
		"c.go": "package testonly\n\n// Thing holds hidden.\ntype Thing struct{ h hidden }\n\ntype hidden struct{ X int }\n\n" +
			"// Pub embeds inner.\ntype Pub struct{ inner }\n\ntype inner struct{}\n\n// Name names inner.\nfunc (inner) Name() string { return \"inner\" }\n",
		"export_test.go": "package testonly\n\nfunc (t Thing) Peek() hidden { return t.h }\n\nfunc (inner) Debug() {}\n\n" +
			"func (Pub) Name() string { return \"pub\" }\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().ExportExactly("Thing", "Pub", "Pub.Name").Check(rec)

	// Assert
	wantErrors(t, rec, nil)
}

func Test_xxj27pqzyw_ExportExactlyRejectsInvalidNamesButNotUnexportedTypes(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Packages().Must().ExportExactly().ExportExactly("load").ExportExactly("Code.packages").
		ExportExactly("A.B.C").ExportExactly("Load()").ExportExactly("Load", "Load").ExportExactly("impl.Do").
		ExportExactly("impl.do").ExportExactly("1impl.Do").Check(rec)

	// Assert
	const chain = `ssca: Packages().Must().ExportExactly().ExportExactly("load").ExportExactly("Code.packages").ExportExactly("A.B.C").ExportExactly("Load()").ExportExactly("Load", "Load").ExportExactly("impl.Do").ExportExactly("impl.do").ExportExactly("1impl.Do"): `
	const want = ": want an exported identifier, or an identifier and an exported one joined by a dot"
	wantErrors(t, rec, []string{
		chain + "ExportExactly(): no name",
		chain + `ExportExactly("load"): invalid name "load"` + want,
		chain + `ExportExactly("Code.packages"): invalid name "Code.packages"` + want,
		chain + `ExportExactly("A.B.C"): invalid name "A.B.C"` + want,
		chain + `ExportExactly("Load()"): invalid name "Load()"` + want,
		chain + `ExportExactly("Load", "Load"): "Load" listed twice`,
		chain + `ExportExactly("impl.do"): invalid name "impl.do"` + want,
		chain + `ExportExactly("1impl.Do"): invalid name "1impl.Do"` + want,
	})
}

func Test_sye6227b7j_ExportExactlyPinsMethodsPromotedFromEmbeddedDefinedTypes(t *testing.T) {
	t.Parallel()
	// Arrange: S embeds counter, a type defined over int, and P a pointer to it; counter's method
	// Inc is theirs.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module kinds\n\ngo 1.27\n",
		"a.go": "package kinds\n\ntype counter int\n\n// Inc increments.\nfunc (counter) Inc() {}\n\n" +
			"// S embeds counter.\ntype S struct{ counter }\n\n// P embeds a pointer to counter.\ntype P struct{ *counter }\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().ExportExactly("S", "P").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:9:16: package kinds: exports S.Inc, which is not listed [ExportExactly]",
		"/a.go:12:17: package kinds: exports P.Inc, which is not listed [ExportExactly]",
	})
}

func Test_whwkmcz2wp_ExportExactlyNamesMethodsOfAliasReceivers(t *testing.T) {
	t.Parallel()
	// Arrange: T's methods are declared on alias, an unexported alias of it, by value and by pointer.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module aliasrecv\n\ngo 1.27\n",
		"a.go": "package aliasrecv\n\n// T is a type.\ntype T struct{}\n\ntype alias = T\n\n" +
			"// Close closes T.\nfunc (alias) Close() {}\n\n// Open opens T.\nfunc (*alias) Open() {}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().ExportExactly("T", "T.Close", "T.Open").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, nil)
}

func Test_s2bjjr9gck_ExportExactlyPinsMembersReachedThroughConstraints(t *testing.T) {
	t.Parallel()
	// Arrange: Run's type parameter is constrained by the unexported interface doer, and Box's by a
	// union whose terms name the unexported small.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module constraints\n\ngo 1.27\n",
		"a.go": "package constraints\n\ntype doer interface{ Do() }\n\n// Run runs v.\nfunc Run[T doer](v T) { v.Do() }\n\n" +
			"type small int8\n\n// Twice doubles.\nfunc (small) Twice() {}\n\n" +
			"// Box holds a value.\ntype Box[T interface{ ~int | small }] struct{}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().ExportExactly("Run", "Box").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:3:22: package constraints: exports doer.Do, which is not listed [ExportExactly]",
		"/a.go:11:14: package constraints: exports small.Twice, which is not listed [ExportExactly]",
	})
}

func Test_hejb56fz6s_ExportExactlyPinsTheFieldsOfAnExportedVarsStruct(t *testing.T) {
	t.Parallel()
	// Arrange: Config is declared with an unnamed struct, which embeds the unexported impl; Ptr points
	// to one.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module config\n\ngo 1.27\n",
		"a.go": "package config\n\ntype impl struct{ Level int }\n\n// Config is the configuration.\nvar Config struct {\n" +
			"\tPort int\n\thost string\n\timpl\n}\n\n// Ptr points to one.\nvar Ptr = &struct{ Name string }{}\n",
	})
	code := loaded(t, ssca.Module(dir), ssca.OptOut(ssca.PackageVar, "config.Config", "the fixture's var"),
		ssca.OptOut(ssca.PackageVar, "config.Ptr", "the fixture's var"))

	// Act
	code.Packages().Must().ExportExactly("Config", "Ptr").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:7:2: package config: exports Config.Port, which is not listed [ExportExactly]",
		"/a.go:9:2: package config: exports Config.Level, which is not listed [ExportExactly]",
		"/a.go:13:20: package config: exports Ptr.Name, which is not listed [ExportExactly]",
	})
}

func Test_ab2rpr9xne_ExportExactlyPinsMembersOfDefinedTypesWhereTheirTypeIsDeclared(t *testing.T) {
	t.Parallel()
	// Arrange: T2 is defined over the exported T1, which pins what it gains from impl; T3 over the
	// unexported inner and C over the unexported interface closer, which nothing else pins.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module defined\n\ngo 1.27\n",
		"a.go": "package defined\n\ntype impl struct{ X int }\n\n// Do does.\nfunc (impl) Do() {}\n\n" +
			"// T1 embeds impl.\ntype T1 struct{ impl }\n\n// T2 is defined over T1.\ntype T2 T1\n\n" +
			"type inner struct {\n\tY int\n\timpl\n}\n\n// T3 is defined over inner.\ntype T3 inner\n\n" +
			"type closer interface{ Close() error }\n\n// C is defined over closer.\ntype C closer\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().ExportExactly("T1", "T1.X", "T1.Do", "T2", "T3", "C").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:15:2: package defined: exports T3.Y, which is not listed [ExportExactly]",
		"/a.go:16:2: package defined: exports T3.Do, which is not listed [ExportExactly]",
		"/a.go:16:2: package defined: exports T3.X, which is not listed [ExportExactly]",
		"/a.go:22:24: package defined: exports C.Close, which is not listed [ExportExactly]",
	})
}

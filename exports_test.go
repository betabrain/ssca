package ssca_test

import (
	"testing"

	"10kpm/ssca"
)

func Test_ya9qxgzn_ExportExactlyPinsTopLevelNames(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/exports/bad/...", []string{
			"ssca: testdata/conditions/exports/bad/api/api.go:2:1: package api: does not export ErrClosed, which is listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:2:1: package api: does not export High, which is listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:12:2: package api: exports Extra, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:16:5: package api: exports Count, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:22:6: package api: exports Close, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/exports/bad/api/api.go:28:6: package api: exports Unlisted, which is not listed [ExportExactly]",
		}},
		{"good", "./testdata/conditions/exports/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Packages().Must().ExportExactly("Version", "Low", "High", "ErrClosed", "Open", "Store").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_dbqrdn1r_ExportExactlyPinsMembersOfExportedTypes(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/members/bad/...", []string{
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export Box.Grow, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export Box.Lid, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export List.Items, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:18:2: package shape: exports Box.Color, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:28:15: package shape: exports Box.Shrink, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:36:2: package shape: exports Shape.Perimeter, which is not listed [ExportExactly]",
		}},
		{"good", "./testdata/conditions/members/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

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

func Test_f3xtjzwe_ExportExactlyNamesMethodsOfEveryReceiverForm(t *testing.T) {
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
	code := ssca.Load(rec, dir)

	// Act
	code.Packages().Must().ExportExactly("T", "T.M", "Pair", "Pair.Swap").Check(rec)

	// Assert
	wantErrors(t, rec, nil)
}

func Test_w6ab7vpa_ExportExactlyPinsDeclaredMembersOfExportedTypes(t *testing.T) {
	t.Parallel()
	// The members fixture embeds exported types alone: Base, the generic List and Pair, and
	// fmt.Stringer, whose members are pinned where they are declared.
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/members/bad/...", []string{
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export Box.Grow, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export Box.Lid, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:2:1: package shape: does not export List.Items, which is listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:18:2: package shape: exports Box.Color, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:28:15: package shape: exports Box.Shrink, which is not listed [ExportExactly]",
			"ssca: testdata/conditions/members/bad/shape/shape.go:36:2: package shape: exports Shape.Perimeter, which is not listed [ExportExactly]",
		}},
		{"good", "./testdata/conditions/members/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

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

func Test_p5retkcn_ExportExactlyNamesDeclaredMethodsOfEveryReceiverForm(t *testing.T) {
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
	code := ssca.Load(rec, dir)

	// Act
	code.Packages().Must().ExportExactly("T", "T.M", "Pair", "Pair.Swap").Check(rec)

	// Assert
	wantErrors(t, rec, nil)
}

func Test_kq6xfs75_ExportExactlyPinsMembersPromotedFromUnexportedTypes(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/promoted's Box embeds inner, which embeds deep, beside *other and the
	// exported Base; Shape embeds the unexported interface sizer. The list names what each type
	// declares itself but Box's Label, which shadows inner's and is reported once.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/promoted/...")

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

func Test_zt04he09_ExportExactlyPinsMembersOfReachedUnexportedTypes(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/reached's New returns *impl, whose exported field has the type part; the
	// exported Var holds *kept in a map of slices; Held reaches arg as a type argument, Lanes lane
	// through a channel of arrays, Getter got through an interface, the alias Exposed aliased, and
	// Wrap wrapper, which gains mixin's method; nothing exported reaches unseen.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/reached/...")

	// Act
	code.Packages().Must().ExportExactly("New", "Var", "impl.Do", "part.Value", "Holder", "Holder.Item", "Held",
		"Lanes", "Getter", "Exposed", "Wrap").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/reached/reached.go:10:2: package reached: exports impl.Field, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:33:13: package reached: exports kept.Keep, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:58:12: package reached: exports arg.Arg, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:67:13: package reached: exports lane.Lane, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:76:12: package reached: exports got.Got, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:85:16: package reached: exports aliased.Aliased, which is not listed [ExportExactly]",
		"ssca: testdata/reached/reached.go:92:2: package reached: exports wrapper.Mix, which is not listed [ExportExactly]",
	})
}

func Test_xx09j5mk_ExportExactlyRejectsInvalidNamesButNotUnexportedTypes(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := ssca.Load(rec, selectFixture)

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

func Test_z7ta72a3_ExportExactlyRejectsInvalidNames(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := ssca.Load(rec, selectFixture)

	// Act
	code.Packages().Must().ExportExactly().ExportExactly("load").ExportExactly("Code.packages").
		ExportExactly("A.B.C").ExportExactly("Load()").ExportExactly("Load", "Load").Check(rec)

	// Assert
	const chain = `ssca: Packages().Must().ExportExactly().ExportExactly("load").ExportExactly("Code.packages").ExportExactly("A.B.C").ExportExactly("Load()").ExportExactly("Load", "Load"): `
	const want = ": want an exported identifier, or two joined by a dot"
	wantErrors(t, rec, []string{
		chain + "ExportExactly(): no name",
		chain + `ExportExactly("load"): invalid name "load"` + want,
		chain + `ExportExactly("Code.packages"): invalid name "Code.packages"` + want,
		chain + `ExportExactly("A.B.C"): invalid name "A.B.C"` + want,
		chain + `ExportExactly("Load()"): invalid name "Load()"` + want,
		chain + `ExportExactly("Load", "Load"): "Load" listed twice`,
	})
}

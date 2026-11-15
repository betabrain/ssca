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

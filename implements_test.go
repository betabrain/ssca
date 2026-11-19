package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The type selectors run on testdata/kinds, whose package kinds/shapes declares Reader, which
// reads by value; Writer, which embeds sync.Mutex and reads through its pointer; Locked, which
// embeds *sync.Mutex; Named, which holds a mutex in a named field; the interface Source, which
// embeds io.Reader; Wrapper, a struct embedding io.Reader; Outer, which embeds Writer; Plain; and
// the constraint Number. They list what a selection holds by MatchName("^$"), as the selection
// tests do.

const kindsFixture = "./testdata/kinds"

// The types of testdata/kinds as MatchName("^$") reports them.
const (
	kindReader  = "ssca: testdata/kinds/shapes/shapes.go:9:6: type Reader: name does not match ^$ [MatchName]"
	kindWriter  = "ssca: testdata/kinds/shapes/shapes.go:15:6: type Writer: name does not match ^$ [MatchName]"
	kindLocked  = "ssca: testdata/kinds/shapes/shapes.go:21:6: type Locked: name does not match ^$ [MatchName]"
	kindNamed   = "ssca: testdata/kinds/shapes/shapes.go:24:6: type Named: name does not match ^$ [MatchName]"
	kindSource  = "ssca: testdata/kinds/shapes/shapes.go:27:6: type Source: name does not match ^$ [MatchName]"
	kindWrapper = "ssca: testdata/kinds/shapes/shapes.go:30:6: type Wrapper: name does not match ^$ [MatchName]"
	kindOuter   = "ssca: testdata/kinds/shapes/shapes.go:33:6: type Outer: name does not match ^$ [MatchName]"
	kindPlain   = "ssca: testdata/kinds/shapes/shapes.go:36:6: type Plain: name does not match ^$ [MatchName]"
	kindNumber  = "ssca: testdata/kinds/shapes/shapes.go:39:6: type Number: name does not match ^$ [MatchName]"
)

func Test_q701ptmk9h_ImplementingAndNotImplementingPartitionTheTypes(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(kindsFixture))
	cases := []selectCase{
		{"Implementing", code.Types().Implementing("io.Reader").Must().MatchName("^$"), []string{
			kindReader, kindWriter, kindSource, kindWrapper, kindOuter,
		}},
		{"NotImplementing", code.Types().NotImplementing("io.Reader").Must().MatchName("^$"), []string{
			kindLocked, kindNamed, kindPlain, kindNumber,
		}},
		{"a predeclared interface", code.Types().Implementing("error").AllowEmpty().Must().MatchName("^$"), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: Writer reads through its pointer, Outer through the pointer to the Writer it
			// embeds, Source by the methods of its interface.
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_c309w5gn9s_EmbeddingAndNotEmbeddingPartitionTheTypes(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(kindsFixture))
	cases := []selectCase{
		{"a struct type", code.Types().Embedding("sync.Mutex").Must().MatchName("^$"), []string{kindWriter, kindLocked}},
		{"not a struct type", code.Types().NotEmbedding("sync.Mutex").Must().MatchName("^$"), []string{
			kindReader, kindNamed, kindSource, kindWrapper, kindOuter, kindPlain, kindNumber,
		}},
		{"an interface type", code.Types().Embedding("io.Reader").Must().MatchName("^$"), []string{kindSource, kindWrapper}},
		{"a type of the module", code.Types().Embedding("kinds/shapes.Writer").Must().MatchName("^$"), []string{kindOuter}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: Named's mutex is a named field, Outer's is promoted from the Writer it embeds.
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_sqyd3vst31_InterfacesAndNonInterfacesPartitionTheTypes(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(kindsFixture))
	cases := []selectCase{
		{"Interfaces", code.Types().Interfaces().Must().MatchName("^$"), []string{kindSource, kindNumber}},
		{"NonInterfaces", code.Types().NonInterfaces().Must().MatchName("^$"), []string{
			kindReader, kindWriter, kindLocked, kindNamed, kindWrapper, kindOuter, kindPlain,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: Number is a constraint, an interface type.
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

// Implement and NotImplement run on testdata/conditions/implements: implements/domain declares the
// interface Repository, whose method Save takes a domain.Entity. In persistence, Store and the
// generic Box implement it through their pointers on both sides, and Cache in good alone; in web,
// Handler implements it in bad alone.

func Test_axas9y35yf_ImplementReportsTypesThatDoNotImplement(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/implements/bad", []string{
			"ssca: testdata/conditions/implements/bad/persistence/persistence.go:18:6: type Cache: does not implement implements/domain.Repository [Implement]",
		}},
		{"good", "./testdata/conditions/implements/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: the interface Reader is left out.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Packages().Inside("implements/persistence").Types().NonInterfaces().Must().Implement("implements/domain.Repository").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_axas9y35yf_NotImplementReportsTypesThatImplement(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/implements/bad", []string{
			"ssca: testdata/conditions/implements/bad/web/web.go:6:6: type Handler: implements implements/domain.Repository [NotImplement]",
		}},
		{"good", "./testdata/conditions/implements/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Packages().At("implements/web").Types().Must().NotImplement("implements/domain.Repository").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

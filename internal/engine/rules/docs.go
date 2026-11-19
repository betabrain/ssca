package rules

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// errNoDoc and errDocStart are what a doc comment can lack.
var (
	errNoDoc    = errors.New("no doc comment")
	errDocStart = errors.New("doc comment does not start with")
)

// docRefusals refuses, in the non-test files of every package but a package main, each exported
// name as revive's exported rule reaches it (GO-24) without a doc comment that starts with its name:
// a function; a method whose name and receiver type are exported, the type as written or as the type
// an alias of it names; a type, whose comment may start with A, An or The; and each name of a const
// or var declaration. A type or value spec without a doc comment of its own, directives aside, has
// its declaration's; in a parenthesised const or var group that doc comment covers the specs without
// one, whatever it starts with. Each refusal is scoped to the declaration, path.Name, a method
// path.Type.Name.
func docRefusals(module model.Module) []scoped {
	var found []scoped
	for _, pkg := range module.Packages() {
		for _, file := range pkg.Files() {
			if file.IsTest() || file.Syntax().Name.Name == "main" {
				continue
			}
			for _, decl := range file.Syntax().Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					found = append(found, funcDocRefusals(pkg, file, d)...)
				case *ast.GenDecl:
					found = append(found, genDocRefusals(pkg, d)...)
				}
			}
		}
	}
	return found
}

// funcDocRefusals refuses an exported function or method without a doc comment that starts with
// its name.
func funcDocRefusals(pkg model.Package, file model.File, fn *ast.FuncDecl) []scoped {
	u := chain.FuncUnit{Pkg: pkg, File: file, Decl: fn, Info: file.Info()}
	if !chain.IsExportedFunc(u) {
		return nil
	}
	kind := "function"
	scope := pkg.Path() + "." + fn.Name.Name
	if base := chain.ReceiverBase(u.Info, fn); base != "" {
		kind = "method"
		scope = pkg.Path() + "." + base + "." + fn.Name.Name
	}
	if obj, ok := u.Info.Defs[fn.Name].(*types.Func); ok && funcName(obj) != "" {
		scope = funcName(obj)
	}
	return docRefusal(fn.Name, kind, scope, judgeDoc(fn.Doc, fn.Name.Name))
}

// genDocRefusals refuses each exported name of a type, const or var declaration without a doc
// comment that starts with its name.
func genDocRefusals(pkg model.Package, gen *ast.GenDecl) []scoped {
	var found []scoped
	for _, spec := range gen.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if s.Name.IsExported() {
				doc := ownDoc(s.Doc, gen)
				found = append(found, docRefusal(s.Name, "type", pkg.Path()+"."+s.Name.Name, judgeDoc(doc, s.Name.Name, "A", "An", "The"))...)
			}
		case *ast.ValueSpec:
			kind := "var"
			if gen.Tok == token.CONST {
				kind = "const"
			}
			for _, name := range s.Names {
				if !name.IsExported() {
					continue
				}
				var err error
				if hasText(s.Doc) || !gen.Lparen.IsValid() {
					err = judgeDoc(ownDoc(s.Doc, gen), name.Name)
				} else if !hasText(gen.Doc) {
					err = errNoDoc
				}
				found = append(found, docRefusal(name, kind, pkg.Path()+"."+name.Name, err)...)
			}
		}
	}
	return found
}

// docRefusal is the refusal of the declaration that name declares, of the kind and scope, when err
// says what its doc comment lacks; none when err is nil.
func docRefusal(name *ast.Ident, kind, scope string, err error) []scoped {
	if err == nil {
		return nil
	}
	return []scoped{{name.Pos(), kind + " " + scope + ": " + err.Error(), scope}}
}

// ownDoc is a spec's doc comment, or its declaration's where the spec has none, directives aside.
func ownDoc(doc *ast.CommentGroup, gen *ast.GenDecl) *ast.CommentGroup {
	if hasText(doc) {
		return doc
	}
	return gen.Doc
}

// hasText reports whether a comment group holds text besides directives.
func hasText(doc *ast.CommentGroup) bool {
	return doc != nil && strings.TrimSpace(doc.Text()) != ""
}

// judgeDoc checks that doc starts with name, after one of the articles when any are given and name
// is not that article itself.
func judgeDoc(doc *ast.CommentGroup, name string, articles ...string) error {
	if doc == nil {
		return errNoDoc
	}
	words := strings.Fields(doc.Text())
	if len(words) == 0 {
		return errNoDoc
	}
	if words[0] != name && len(words) > 1 && slices.Contains(articles, words[0]) {
		words = words[1:]
	}
	if words[0] != name {
		return fmt.Errorf("%w %s", errDocStart, name)
	}
	return nil
}

package load

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The fixed defaults that refuse what could circumvent ssca's rules (spec ADR-0012): code that
// no Go file shows, and references that no rule can see. Each refusal is a problem of the load,
// file:line:col: detail [Rule], kept apart from the load errors, so that a refusal a file holds is
// listed once whatever configurations read it and names none of them. A file that no declared
// configuration builds is refused in load.go ([Unbuilt]). An import of unsafe is the one of them
// an opt-out names (spec ADR-0020): its refusal carries the rule Unsafe and its file as the scope.

// unsafeRule is the rule an opt-out names to leave out the refusals of a file's imports of unsafe;
// ssca's Default Unsafe is named so.
const unsafeRule = "Unsafe"

// refuse records the refusal of rule at position, file:line:col, with detail, which no opt-out
// leaves out.
func (l *loader) refuse(position, detail, rule string) {
	l.refuseIn(position, detail, rule, "")
}

// refuseIn records the refusal of rule at position, file:line:col, with detail, which an opt-out
// of rule that names scope leaves out; "" for none.
func (l *loader) refuseIn(position, detail, rule, scope string) {
	text := position + ": " + detail + " [" + rule + "]"
	if scope == "" {
		l.refused = append(l.refused, Refusal{Text: text})
		return
	}
	l.refused = append(l.refused, Refusal{Text: text, Rule: rule, Scope: scope})
}

// scanDir lists the files of directory as go build reads them, leaving out those whose names start
// with _ or ., which it ignores, and returns the .go files that import C and that the
// configuration's constraints build, each refused at that import ([Cgo]) unless it is a test file
// of a directory the walk does not list, whose test files the load does not read. In a directory
// the walk lists, it records the .go files whose //go:build line is ignore alone (ignored.go). When
// the directory holds a .go file, and so is a package's, it refuses each file go build hands to
// another tool at its first line, assembly ([Assembly]) and the others ([OtherSource]), whatever
// the constraints say of it. A directory it cannot read is go/build's to report.
func (l *loader) scanDir(directory string, walked bool) (cgo []string) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil
	}
	hasGo := false
	var foreign []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
			continue
		}
		switch ext := filepath.Ext(name); {
		case ext == ".go":
			hasGo = true
			fset, header := l.header(filepath.Join(directory, name))
			if position, ok := l.importOfC(directory, name, fset, header); ok {
				cgo = append(cgo, name)
				if walked || !strings.HasSuffix(name, "_test.go") {
					l.refuse(position, "imports C, which cgo would build with code no rule reads", "Cgo")
				}
			}
			if walked && ignoredAlone(header) {
				l.recordScript(filepath.Join(directory, name))
			}
		case isAssembly(ext) || slices.Contains(otherSources(), ext):
			foreign = append(foreign, filepath.Join(directory, name))
		}
	}
	if !hasGo {
		return cgo
	}
	for _, path := range foreign {
		if isAssembly(filepath.Ext(path)) {
			l.refuse(l.name(path)+":1:1", "assembly, whose code no rule reads", "Assembly")
		} else {
			l.refuse(l.name(path)+":1:1", "a source go build hands to another tool, whose code no rule reads", "OtherSource")
		}
	}
	return cgo
}

// isAssembly reports whether ext is the extension of an assembly file, as go/build reads it.
func isAssembly(ext string) bool { return ext == ".s" || ext == ".S" || ext == ".sx" }

// otherSources returns the extensions, but assembly's, of the files go build hands to another
// tool, as go/build reads a file's name: C, C++, Objective-C, their headers, Fortran, SWIG and
// system objects.
func otherSources() []string {
	return []string{
		".c", ".cc", ".cpp", ".cxx", ".m", ".h", ".hh", ".hpp", ".hxx", ".f", ".F", ".for", ".f90", ".swig", ".swigcxx", ".syso",
	}
}

// header parses the .go file at path up to its imports, with its comments, into a file set of its
// own; a nil file for one it cannot read or that does not parse, which is go/build's to report.
func (l *loader) header(path string) (*token.FileSet, *ast.File) {
	fset := token.NewFileSet()
	src, err := readSource(path)
	if err != nil {
		return fset, nil
	}
	file, err := parser.ParseFile(fset, l.name(path), src, parser.ImportsOnly|parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return fset, nil
	}
	return fset, file
}

// importOfC returns the position of the path of the import of C in file, the header of the .go file
// name of directory, as the file holds it, when the file imports C and the configuration's
// constraints build it; nothing for a nil file.
func (l *loader) importOfC(directory, name string, fset *token.FileSet, file *ast.File) (string, bool) {
	if file == nil {
		return "", false
	}
	for _, spec := range file.Imports {
		if spec.Path.Value != `"C"` {
			continue
		}
		if match, err := l.ctxt.MatchFile(directory, name); err != nil || !match {
			return "", false
		}
		return fset.PositionFor(spec.Path.Pos(), false).String(), true
	}
	return "", false
}

// refuseSyntax records what file holds that the defaults refuse by its syntax alone: each import of
// unsafe, at its path ([Unsafe]), scoped to the file, and each //go:linkname directive
// ([Linkname]), a line comment that starts with it followed by a space, a tab or its end, wherever
// it stands.
func (l *loader) refuseSyntax(file *ast.File) {
	for _, spec := range file.Imports {
		if path, err := strconv.Unquote(spec.Path.Value); err == nil && path == "unsafe" {
			scope := l.fileScope(l.fset.File(file.Pos()).Name())
			l.refuseIn(l.position(spec.Path.Pos()), "imports unsafe, which reaches memory past the types rules read", unsafeRule, scope)
		}
	}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			rest, ok := strings.CutPrefix(comment.Text, "//go:linkname")
			if ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
				l.refuse(l.position(comment.Pos()), "//go:linkname ties a name to code its declaration does not show", "Linkname")
			}
		}
	}
}

// position names pos as its file holds it, whatever //line directives say.
func (l *loader) position(pos token.Pos) string { return l.fset.PositionFor(pos, false).String() }

// refuseReflect records each use, called or taken as a value, of a method that reaches code
// through reflect by name ([ReflectByName]) in the files of the packages the load builds: the
// walked packages with their test files, and the packages of the module they import with their
// non-test files, each file with the type information it was checked with. A file whose package
// did not type-check is judged as far as it did.
func (l *loader) refuseReflect(walked []*dir) {
	for _, d := range l.dirs {
		l.refuseReflectIn(d.files, d.info)
		if slices.Contains(walked, d) {
			l.refuseReflectIn(d.tests, d.tinfo)
			l.refuseReflectIn(d.xtests, d.xinfo)
		}
	}
}

// refuseReflectIn records the uses of methods that reach code through reflect by name in files,
// by info; nothing for a nil info.
func (l *loader) refuseReflectIn(files []*ast.File, info *types.Info) {
	if info == nil {
		return
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			fn, ok := info.Uses[sel.Sel].(*types.Func)
			if !ok {
				return true
			}
			if name, as, found := throughReflect(fn); found {
				detail := "uses " + name
				if as != "" {
					detail += ", which " + as + " can stand behind"
				}
				l.refuse(l.position(sel.Sel.Pos()), detail+", a call through reflect that no reference shows", "ReflectByName")
			}
			return true
		})
	}
}

// reflectByName returns the methods of package reflect that reach code by name, by the name of
// the type that declares them.
func reflectByName() map[string][]string {
	return map[string][]string{
		"Value": {"Call", "CallSlice", "Method", "MethodByName"},
		"Type":  {"Method", "MethodByName"},
	}
}

// throughReflect reports whether fn, a used function, is a method that reaches code through reflect
// by name: one of reflectByName's, named by its full name; or a method of an interface, or of a
// type parameter's constraint, with the name and signature of one of them, which a reflect.Value or
// reflect.Type can stand behind, named by its full name and that of the method of reflect, as.
func throughReflect(fn *types.Func) (name, as string, found bool) {
	recv := fn.Signature().Recv()
	if recv == nil {
		return "", "", false
	}
	if typeName, ok := reflectType(recv.Type()); ok {
		return fn.Origin().FullName(), "", slices.Contains(reflectByName()[typeName], fn.Name())
	}
	if !types.IsInterface(recv.Type()) {
		return "", "", false
	}
	reflect := reflectOf(fn.Signature())
	if reflect == nil {
		return "", "", false
	}
	for _, typeName := range []string{"Value", "Type"} {
		obj, ok := reflect.Scope().Lookup(typeName).(*types.TypeName)
		if !ok || !slices.Contains(reflectByName()[typeName], fn.Name()) {
			continue
		}
		method, _, _ := types.LookupFieldOrMethod(obj.Type(), false, reflect, fn.Name())
		if m, ok := method.(*types.Func); ok && types.Identical(m.Type(), fn.Type()) {
			return fn.Origin().FullName(), m.FullName(), true
		}
	}
	return "", "", false
}

// reflectType returns the name of t when it is reflect.Value or reflect.Type.
func reflectType(t types.Type) (string, bool) {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "reflect" {
		return "", false
	}
	name := named.Obj().Name()
	return name, name == "Value" || name == "Type"
}

// reflectOf returns package reflect when a parameter or result of sig is of one of its named
// types or a slice of one, as each signature of reflectByName's methods has; nil otherwise, when no
// such signature can be sig's.
func reflectOf(sig *types.Signature) *types.Package {
	for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
		for v := range tuple.Variables() {
			t := v.Type()
			if slice, ok := t.(*types.Slice); ok {
				t = slice.Elem()
			}
			if named, ok := types.Unalias(t).(*types.Named); ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "reflect" {
				return named.Obj().Pkg()
			}
		}
	}
	return nil
}

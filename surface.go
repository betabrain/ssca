package ssca

import (
	"go/ast"
	"go/token"
	"go/types"

	"10kpm/ssca/internal/model"
)

// The part of a package's exported surface that its declarations do not show by name: the
// unexported types its exported names reach, whose exported members a caller can use, and the
// members an exported type gains from the unexported types it embeds.

// reachedTypes returns the names of the unexported types of the package of files that its exported
// names reach: through the type of an exported const or var, the signature of an exported
// function, or an exported member of an exported or a reached type, a field's type, a method's
// signature or a type argument among them.
func reachedTypes(files []model.File) map[string]bool {
	r := reach{reached: map[string]bool{}, exposed: map[*types.Named]bool{}}
	for _, file := range files {
		info := file.Info()
		for _, decl := range file.Syntax().Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					r.visitObject(info.Defs[d.Name])
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					r.visitSpec(info, spec)
				}
			}
		}
	}
	return r.reached
}

// reach walks the types a package's exported surface shows a caller.
type reach struct {
	pkg     *types.Package
	reached map[string]bool       // the unexported types reached, by name
	exposed map[*types.Named]bool // the types whose members were walked
}

func (r *reach) visitSpec(info *types.Info, spec ast.Spec) {
	switch s := spec.(type) {
	case *ast.ValueSpec:
		for _, name := range s.Names {
			if name.IsExported() {
				r.visitObject(info.Defs[name])
			}
		}
	case *ast.TypeSpec:
		if s.Name.IsExported() {
			r.visitObject(info.Defs[s.Name])
		}
	}
}

// visitObject walks the type of an exported object of the package.
func (r *reach) visitObject(obj types.Object) {
	if obj == nil {
		return
	}
	r.pkg = obj.Pkg()
	if tn, ok := obj.(*types.TypeName); ok && !tn.IsAlias() {
		if named, ok := tn.Type().(*types.Named); ok {
			r.expose(named)
			return
		}
	}
	r.visit(obj.Type())
}

// visit walks a type a caller sees, and records each unexported type of the package in it.
func (r *reach) visit(t types.Type) {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		for arg := range t.TypeArgs().Types() {
			r.visit(arg)
		}
		obj := t.Origin().Obj()
		if obj.Pkg() == r.pkg && !obj.Exported() {
			r.reached[obj.Name()] = true
			r.expose(t.Origin())
		}
	case *types.Pointer:
		r.visit(t.Elem())
	case *types.Slice:
		r.visit(t.Elem())
	case *types.Array:
		r.visit(t.Elem())
	case *types.Chan:
		r.visit(t.Elem())
	case *types.Map:
		r.visit(t.Key())
		r.visit(t.Elem())
	case *types.Signature:
		r.visit(t.Params())
		r.visit(t.Results())
	case *types.Tuple:
		if t == nil {
			return
		}
		for v := range t.Variables() {
			r.visit(v.Type())
		}
	case *types.Struct:
		for field := range t.Fields() {
			r.visitField(field)
		}
	case *types.Interface:
		for method := range t.Methods() {
			if method.Exported() {
				r.visit(method.Type())
			}
		}
	}
}

// visitField walks a field a caller sees: an exported field's type, and the members promoted from
// an unexported embedded type.
func (r *reach) visitField(field *types.Var) {
	switch {
	case field.Exported():
		r.visit(field.Type())
	case field.Embedded():
		if named, ok := embeddedNamed(field.Type()); ok {
			r.expose(named)
		}
	}
}

// expose walks the members of a named type a caller sees: its underlying type's and its exported
// methods' signatures.
func (r *reach) expose(named *types.Named) {
	if r.exposed[named] {
		return
	}
	r.exposed[named] = true
	r.visit(named.Underlying())
	for method := range named.Methods() {
		if method.Exported() {
			r.visit(method.Type())
		}
	}
}

// embeddedNamed is the named type an embedded field holds, through a pointer.
func embeddedNamed(t types.Type) (*types.Named, bool) {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	return named, ok
}

// member is one name a type shows a caller, and where it is reported.
type member struct {
	name string
	pos  token.Pos
}

// promoted returns the exported members a type declared by spec gains from the unexported types it
// embeds, directly or through other unexported embedded types, which no other name of the surface
// pins: a struct's fields and methods, each reported at the embedded field it comes through, and
// an interface's methods, each reported where it is declared. A member that a declared one shadows,
// that two embedded types make ambiguous, or that comes through an exported embedded type, is
// pinned elsewhere or not at all.
func promoted(info *types.Info, spec *ast.TypeSpec) []member {
	obj, ok := info.Defs[spec.Name].(*types.TypeName)
	if !ok || obj.IsAlias() {
		return nil
	}
	named, ok := obj.Type().(*types.Named)
	if !ok {
		return nil
	}
	switch under := named.Underlying().(type) {
	case *types.Struct:
		return promotedFields(named, under)
	case *types.Interface:
		return promotedMethods(obj, under)
	default:
		return nil
	}
}

func promotedFields(named *types.Named, st *types.Struct) []member {
	pkg := named.Obj().Pkg()
	var out []member
	seen := map[string]bool{}
	for _, name := range candidates(st, pkg, map[*types.Named]bool{}) {
		if seen[name] {
			continue
		}
		seen[name] = true
		obj, index, _ := types.LookupFieldOrMethod(types.NewPointer(named), false, pkg, name)
		if obj == nil || len(index) < 2 || !throughUnexported(st, index[:len(index)-1]) {
			continue
		}
		out = append(out, member{name: name, pos: st.Field(index[0]).Pos()})
	}
	return out
}

// candidates are the exported names of the fields and methods of the unexported types of pkg that
// st embeds, directly or through other such types, an interface's own methods included.
func candidates(st *types.Struct, pkg *types.Package, walked map[*types.Named]bool) []string {
	var names []string
	for field := range st.Fields() {
		named, ok := embeddedNamed(field.Type())
		if !field.Embedded() || !ok || named.Obj().Exported() || named.Obj().Pkg() != pkg || walked[named] {
			continue
		}
		walked[named] = true
		for method := range named.Methods() {
			if method.Exported() {
				names = append(names, method.Name())
			}
		}
		switch inner := named.Underlying().(type) {
		case *types.Struct:
			for f := range inner.Fields() {
				if f.Exported() {
					names = append(names, f.Name())
				}
			}
			names = append(names, candidates(inner, pkg, walked)...)
		case *types.Interface:
			for _, method := range ownMethods(inner, pkg) {
				names = append(names, method.Name())
			}
		}
	}
	return names
}

// throughUnexported reports whether every embedded field the path of indexes passes, starting in
// st, holds an unexported type: a struct, or last an interface, whose method ends the path.
func throughUnexported(st *types.Struct, path []int) bool {
	for n, i := range path {
		named, ok := embeddedNamed(st.Field(i).Type())
		if !ok || named.Obj().Exported() {
			return false
		}
		switch under := named.Underlying().(type) {
		case *types.Struct:
			st = under
		case *types.Interface:
			return n == len(path)-1
		default:
			return false
		}
	}
	return true
}

// promotedMethods are the exported methods an interface gains from the unexported interfaces it
// embeds and declares no other way.
func promotedMethods(obj *types.TypeName, iface *types.Interface) []member {
	declared := map[string]bool{}
	for method := range iface.ExplicitMethods() {
		declared[method.Name()] = true
	}
	var out []member
	for _, method := range ownMethods(iface, obj.Pkg()) {
		if !declared[method.Name()] {
			out = append(out, member{name: method.Name(), pos: method.Pos()})
		}
	}
	return out
}

// ownMethods are the exported methods of an interface that an unexported interface of pkg declares,
// the interface itself or one it embeds: a method an exported interface declares is pinned there.
func ownMethods(iface *types.Interface, pkg *types.Package) []*types.Func {
	var out []*types.Func
	for method := range iface.Methods() {
		recv := method.Signature().Recv()
		if !method.Exported() || recv == nil {
			continue
		}
		from, ok := types.Unalias(recv.Type()).(*types.Named)
		if ok && from.Obj().Pkg() == pkg && !from.Obj().Exported() {
			out = append(out, method)
		}
	}
	return out
}

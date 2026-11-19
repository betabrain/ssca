package ssca

import (
	"go/ast"
	"go/token"
	"go/types"

	"d9s.ch/golang-stack/ssca/internal/model"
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
		r.visitTypeParams(t.TypeParams())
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
		for i := range t.NumEmbeddeds() {
			r.visitTerm(t.EmbeddedType(i))
		}
	}
}

// visitTypeParams walks the constraints of type parameters, which a caller must satisfy.
func (r *reach) visitTypeParams(params *types.TypeParamList) {
	for param := range params.TypeParams() {
		r.visit(param.Constraint())
	}
}

// visitTerm walks what an interface embeds beside its methods: the terms of a union and a type
// that is no interface, the type set of a constraint. An embedded interface's methods are its own.
func (r *reach) visitTerm(t types.Type) {
	if union, ok := t.(*types.Union); ok {
		for term := range union.Terms() {
			r.visitTerm(term.Type())
		}
		return
	}
	if _, iface := t.Underlying().(*types.Interface); !iface {
		r.visit(t)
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
	r.visitTypeParams(named.TypeParams())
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
// pinned elsewhere or not at all. A type defined over another named type gains no member of its
// own when that type is exported or of another package, which pins them; over an unexported type
// of its package, whose name the list may not hold, it gains that type's declared fields or
// interface methods too.
func promoted(info *types.Info, spec *ast.TypeSpec) []member {
	obj, ok := info.Defs[spec.Name].(*types.TypeName)
	if !ok || obj.IsAlias() {
		return nil
	}
	named, ok := obj.Type().(*types.Named)
	if !ok {
		return nil
	}
	pkg := obj.Pkg()
	switch under := named.Underlying().(type) {
	case *types.Struct:
		if _, literal := ast.Unparen(spec.Type).(*ast.StructType); literal {
			return promotedFields(named, under, pkg)
		}
		if !overUnexported(info, spec, pkg) {
			return nil
		}
		return append(declaredFields(under), promotedFields(named, under, pkg)...)
	case *types.Interface:
		if _, literal := ast.Unparen(spec.Type).(*ast.InterfaceType); literal {
			return promotedMethods(under, pkg, true)
		}
		if !overUnexported(info, spec, pkg) {
			return nil
		}
		return promotedMethods(under, pkg, false)
	default:
		return nil
	}
}

// overUnexported reports whether the type spec declares is defined over an unexported named type
// of pkg.
func overUnexported(info *types.Info, spec *ast.TypeSpec, pkg *types.Package) bool {
	over, ok := types.Unalias(info.TypeOf(spec.Type)).(*types.Named)
	return ok && over.Obj().Pkg() == pkg && !over.Obj().Exported()
}

// declaredFields are the exported fields a struct declares itself, an embedded one by its type's
// name, each reported where it is declared.
func declaredFields(st *types.Struct) []member {
	var out []member
	for field := range st.Fields() {
		if field.Exported() {
			out = append(out, member{name: field.Name(), pos: field.Pos()})
		}
	}
	return out
}

// promotedFields are the exported fields and methods that t, whose struct is st, gains from the
// unexported types of pkg it embeds, each reported at the embedded field it comes through.
func promotedFields(t types.Type, st *types.Struct, pkg *types.Package) []member {
	var out []member
	seen := map[string]bool{}
	for _, name := range candidates(st, pkg) {
		if seen[name] {
			continue
		}
		seen[name] = true
		obj, index, _ := types.LookupFieldOrMethod(types.NewPointer(t), false, pkg, name)
		if obj == nil || len(index) < 2 || !throughUnexported(st, index[:len(index)-1]) {
			continue
		}
		out = append(out, member{name: name, pos: st.Field(index[0]).Pos()})
	}
	return out
}

// candidates are the exported names of the fields and methods of the unexported types of pkg that
// st embeds, directly or through other such types, an interface's own methods included; each
// embedded type is walked once.
func candidates(st *types.Struct, pkg *types.Package) []string {
	walked := map[*types.Named]bool{}
	var walk func(st *types.Struct) []string
	walk = func(st *types.Struct) []string {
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
				names = append(names, walk(inner)...)
			case *types.Interface:
				for _, method := range ownMethods(inner, pkg) {
					names = append(names, method.Name())
				}
			}
		}
		return names
	}
	return walk(st)
}

// throughUnexported reports whether every embedded field the path of indexes passes, starting in
// st, holds an unexported type: a struct, or last a type of any other kind, an interface or one
// defined over a type that is no struct, whose method ends the path.
func throughUnexported(st *types.Struct, path []int) bool {
	for n, i := range path {
		named, ok := embeddedNamed(st.Field(i).Type())
		if !ok || named.Obj().Exported() {
			return false
		}
		under, isStruct := named.Underlying().(*types.Struct)
		if !isStruct {
			return n == len(path)-1
		}
		st = under
	}
	return true
}

// promotedMethods are the exported methods an interface gains from the unexported interfaces of pkg
// it embeds, or, when explicit is false, every exported method an unexported interface of pkg
// declares in it; with explicit, those it declares itself are left out.
func promotedMethods(iface *types.Interface, pkg *types.Package, explicit bool) []member {
	declared := map[string]bool{}
	for method := range iface.ExplicitMethods() {
		declared[method.Name()] = explicit
	}
	var out []member
	for _, method := range ownMethods(iface, pkg) {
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

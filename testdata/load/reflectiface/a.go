package reflectiface

import "reflect"

// Caller has the name and signature of (reflect.Value).Call.
type Caller interface {
	Call(in []reflect.Value) []reflect.Value
}

// Both gains Call from Caller.
type Both interface {
	Caller
	Other()
}

// Indexed has a Method of another signature than reflect's.
type Indexed interface {
	Method(i int) int
}

// Through calls through interfaces a reflect.Value can stand behind.
func Through(c Caller, b Both, i Indexed) int {
	c.Call(nil)
	b.Call(nil)
	return i.Method(0)
}

// Generic calls through a constraint a reflect.Type can stand behind.
func Generic[T interface {
	MethodByName(name string) (reflect.Method, bool)
}](t T) bool {
	_, ok := t.MethodByName("Run")
	return ok
}

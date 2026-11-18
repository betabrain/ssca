package reflectcalls

import "reflect"

// Runner has a method to reach by name.
type Runner struct{}

// Run runs.
func (Runner) Run() {}

// Wrapped gains reflect.Value's methods.
type Wrapped struct{ reflect.Value }

// Own has methods named as reflect's.
type Own struct{}

// Call is the module's, not reflect's.
func (Own) Call(args []reflect.Value) []reflect.Value { return args }

// Method is the module's, not reflect's.
func (Own) Method(int) reflect.Value { return reflect.Value{} }

// ByName calls Run through reflect by its name.
func ByName(v reflect.Value) {
	v.MethodByName("Run").Call(nil)
}

// Others reach methods through reflect in the other ways: a method expression, a method value,
// reflect.Type's methods and a method promoted from an embedded reflect.Value.
func Others(v reflect.Value, t reflect.Type, w Wrapped) []any {
	call := reflect.Value.Call
	slice := v.CallSlice
	_, found := t.MethodByName("Run")
	return []any{call, slice, v.Method(0), t.Method(0), w.Call(nil), found}
}

// Allowed uses reflect in ways that reach nothing by name.
func Allowed(a, b any) bool {
	var o Own
	o.Call(nil)
	o.Method(0)
	return reflect.DeepEqual(a, b) && reflect.TypeOf(a).Kind() == reflect.ValueOf(b).Kind()
}

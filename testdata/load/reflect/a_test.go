package reflectcalls

import "reflect"

func helper(v reflect.Value) []reflect.Value { return v.Method(0).Call(nil) }

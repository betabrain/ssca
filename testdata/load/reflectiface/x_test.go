package reflectiface_test

import "reflect"

type slicer interface {
	CallSlice([]reflect.Value) []reflect.Value
}

func helper(s slicer) []reflect.Value { return s.CallSlice(nil) }

package reflectcalls

import rf "reflect"

// Aliased calls through reflect under another name.
func Aliased(v rf.Value) rf.Value { return v.Method(1) }

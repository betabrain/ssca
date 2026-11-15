package core

func init() {}

// T has a method named init, which is no init function.
type T struct{}

func (T) init() {}

func init() { _ = T{} }

// Value is what the tests call.
func Value() int { return 1 }

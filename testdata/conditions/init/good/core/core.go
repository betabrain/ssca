package core

// T has a method named init, which is no init function.
type T struct{}

func (T) init() {}

func initialize() int { return 1 }

// Value is what the tests call.
func Value() int {
	init := initialize()
	T{}.init()
	return init
}

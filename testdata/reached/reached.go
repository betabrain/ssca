// Package reached is a fixture whose exported names reach unexported types.
package reached

// New returns an unexported type, whose exported members a caller can use.
func New() *impl { return &impl{} }

// impl is reached through New.
type impl struct {
	// Field is impl's exported field.
	Field  part
	hidden int
}

// Do is a method a caller of New can call.
func (*impl) Do() {}

// undo is unexported, so no caller sees it.
func (i *impl) undo() { i.hidden++ }

// part is reached through impl's exported field.
type part int

// Value is part's method.
func (part) Value() int { return 0 }

// Var holds kept, so it reaches kept.
var Var = map[string][]*kept{}

// kept is reached through Var.
type kept struct{}

// Keep is kept's method.
func (kept) Keep() {}

// unseen is reached by nothing exported.
type unseen struct{}

// Unseen is unseen's method, which no caller can reach.
func (unseen) Unseen() {}

func local() unseen { return unseen{} }

var _ = local

// Holder is an exported generic type.
type Holder[T any] struct {
	// Item is the held value.
	Item T
}

// Held reaches arg through a type argument.
var Held Holder[arg]

// arg is reached as a type argument.
type arg struct{}

// Arg is arg's method.
func (arg) Arg() {}

// Lanes reaches lane through a channel of arrays.
var Lanes chan [2]*lane

// lane is reached through Lanes.
type lane struct{}

// Lane is lane's method.
func (lane) Lane() {}

// Getter returns an interface whose method reaches got.
func Getter() interface{ Get() *got } { return nil }

// got is reached through Getter's interface.
type got struct{}

// Got is got's method.
func (got) Got() {}

// Exposed is an alias of an unexported type, which it reaches.
type Exposed = aliased

// aliased is reached through Exposed.
type aliased struct{}

// Aliased is aliased's method.
func (aliased) Aliased() {}

// Wrap returns wrapper, which gains mixin's method.
func Wrap() wrapper { return wrapper{} }

// wrapper is reached through Wrap.
type wrapper struct {
	mixin
}

// mixin is embedded by wrapper: its method is wrapper's.
type mixin struct{}

// Mix is promoted into wrapper.
func (mixin) Mix() {}

// Keyed reaches key through its map's key type.
func Keyed() map[key]int { return nil }

// key is reached as a map's key.
type key struct{ K int }

// Outer gains Get from the unexported inner, and Get's result reaches hidden.
type Outer struct{ inner }

type inner struct{}

// Get returns hidden.
func (inner) Get() hidden { return hidden{} }

// hidden is reached only through the signature of a method Outer gains from inner.
type hidden struct{ H int }

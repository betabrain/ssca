package ssca

import "fmt"

// VarKind is a kind of package-level var that HaveNoVarsExcept can allow.
type VarKind int

// The kinds of package-level var a rule can allow. The zero value is none of them.
const (
	// SentinelError is a var initialized by errors.New or fmt.Errorf.
	SentinelError VarKind = iota + 1
	// CompiledRegexp is a var initialized by regexp.MustCompile.
	CompiledRegexp
	// Embedded is the target of a //go:embed directive: the var it precedes with nothing but
	// blank lines and comments between them.
	Embedded
)

// String names the kind as Go source does, VarKind(n) for a value that is none of them.
func (k VarKind) String() string {
	switch k {
	case SentinelError:
		return "SentinelError"
	case CompiledRegexp:
		return "CompiledRegexp"
	case Embedded:
		return "Embedded"
	default:
		return fmt.Sprintf("VarKind(%d)", int(k))
	}
}

func (k VarKind) valid() bool {
	switch k {
	case SentinelError, CompiledRegexp, Embedded:
		return true
	default:
		return false
	}
}

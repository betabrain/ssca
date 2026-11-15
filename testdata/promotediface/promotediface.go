// Package promotediface is a fixture whose exported structs gain methods from an unexported
// interface they embed.
package promotediface

import "io"

// impl is embedded by S and by inner: its own methods are theirs.
type impl interface {
	// Do is promoted into S, and into U through inner.
	Do()
	// Closer's Close is pinned as io.Closer's.
	io.Closer
}

// S embeds impl.
type S struct {
	impl
}

// inner is embedded by U.
type inner struct {
	impl
}

// U embeds impl through inner.
type U struct {
	inner
}

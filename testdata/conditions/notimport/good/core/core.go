package core

import (
	"os/signal"
	"strings"
)

// Use keeps the imports in use.
func Use() { _, _ = signal.Ignore, strings.ToUpper }

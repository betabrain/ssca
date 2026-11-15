package app

import (
	"onlyimport/lib"
	"onlyimport/lib/deep"
	"strings"
)

// Use keeps the imports in use.
func Use() { lib.Lib(); deep.Deep(); _ = strings.ToUpper }

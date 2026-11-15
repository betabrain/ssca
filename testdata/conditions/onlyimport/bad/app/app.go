package app

import (
	"onlyimport/extra"
	"onlyimport/lib"
	"onlyimport/lib/deep"
	"strings"
)

// Use keeps the imports in use.
func Use() { extra.Extra(); lib.Lib(); deep.Deep(); _ = strings.ToUpper }

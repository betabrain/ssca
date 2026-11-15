package core

import (
	"net/http"
	"os"
	"strings"
)

// Use keeps the imports in use.
func Use() { _, _, _ = http.MethodGet, os.Args, strings.ToUpper }

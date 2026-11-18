// Package tool is an area of its own, beside core.
package tool

import "nested/config"

// Tool names the program.
func Tool() string { return config.Name }

// Secret reads what no surface of config holds.
func Secret() int { return config.Secret }

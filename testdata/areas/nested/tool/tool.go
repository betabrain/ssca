// Package tool lies in no area: the module's own area.
package tool

import "nested/config"

// Tool names the program.
func Tool() string { return config.Name }

// Secret reads what no surface of config holds.
func Secret() int { return config.Secret }

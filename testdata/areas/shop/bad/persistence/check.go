package persistence

import "shop/domain/rules"

// allowed asks the domain's rules, which the domain offers to no area.
func allowed(total int) bool { return rules.Valid(total) }

package a_test

import "tree/a"

func useHelper() int { return a.Helper() }

var _ = useHelper

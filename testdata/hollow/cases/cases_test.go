package cases

import "testing"

// mention names body in the literal it passes to t.Run, and never calls it.
func mention(t *testing.T, body func(*testing.T)) {
	t.Run("case", func(*testing.T) { _ = body })
}

// throwaway calls body on a testing value of its own.
func throwaway(t *testing.T, body func(*testing.T)) {
	t.Run("case", func(*testing.T) { body(new(testing.T)) })
}

// stranger calls body on a testing value it binds a name to.
func stranger(t *testing.T, body func(*testing.T)) {
	t.Run("case", func(t *testing.T) {
		other := new(testing.T)
		body(other)
	})
}

// swapped runs another function in body's place.
func swapped(t *testing.T, body func(*testing.T)) {
	body = func(*testing.T) {}
	t.Run("case", body)
}

// rewritten calls body on its case's own name, after it wrote another value into it.
func rewritten(t *testing.T, body func(*testing.T)) {
	t.Run("case", func(t *testing.T) {
		t = new(testing.T)
		body(t)
	})
}

// unrun calls body in a literal that its case literal never runs.
func unrun(t *testing.T, body func(*testing.T)) {
	t.Run("case", func(t *testing.T) { _ = func() { body(t) } })
}

// later hands body on to run in a literal that never runs.
func later(t *testing.T, body func(*testing.T)) {
	_ = func() { run(t, body) }
}

// run runs body as a case, on the case's own testing value.
func run(t *testing.T, body func(*testing.T)) {
	t.Run("case", func(t *testing.T) {
		t.Helper()
		body(t)
	})
}

// handOn hands body on to run.
func handOn(t *testing.T, body func(*testing.T)) {
	for range 1 {
		run(t, body)
	}
}

func Test_aaaaaaaa_Mentioned(t *testing.T) {
	mention(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_bbbbbbbb_Throwaway(t *testing.T) {
	throwaway(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_gggggggg_Stranger(t *testing.T) {
	stranger(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_hhhhhhhh_Swapped(t *testing.T) {
	swapped(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_jjjjjjjj_Rewritten(t *testing.T) {
	rewritten(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_cccccccc_CalledInALiteralNeverRun(t *testing.T) {
	unrun(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_dddddddd_HandedOnInALiteralNeverRun(t *testing.T) {
	later(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_eeeeeeee_Run(t *testing.T) {
	run(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_ffffffff_HandedOn(t *testing.T) {
	handOn(t, func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

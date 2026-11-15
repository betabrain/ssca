package core

// Run runs.
func Run() {}

func helper() {}

// Engine is exported.
type Engine struct{}

// Start is an exported method of an exported type.
func (Engine) Start() {}

func (e *Engine) stop() {}

type state int

// Next is exported, its receiver is not.
func (state) Next() {}

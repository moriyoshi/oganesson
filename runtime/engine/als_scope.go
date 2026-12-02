package engine

import "github.com/moriyoshi/oganesson/internal/jsvm"

// asyncContext keeps the AsyncLocalStorage frame chain in Ekuma's
// continuation data, which promise jobs capture when they are registered
// and restore when they run.
type asyncContext struct{ vm *jsvm.Runtime }

func newAsyncContext(vm *jsvm.Runtime) *asyncContext { return &asyncContext{vm: vm} }

func (c *asyncContext) capture() *frame {
	f, _ := c.vm.ContinuationData().(*frame)
	return f
}

// enter would replace the current frame for the rest of the running job
// (enterWith, disable). Ekuma sets continuation data only for the duration
// of a callback (upstream hajimehoshi/ekuma#13), so it throws.
func (c *asyncContext) enter(*frame) {
	panic(c.vm.NewTypeError("persistent AsyncLocalStorage scope changes are unavailable on Ekuma"))
}

func (c *asyncContext) runIn(f *frame, fn func() error) (err error) {
	c.vm.WithContinuationData(f, func() { err = fn() })
	return err
}

package gojatarget

import (
	"maps"
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/moriyoshi/oganesson/internal/jsvm"
)

// TestPipeline: bundles and script transforms share one profile, which
// lowers only the module-loader constraints and keeps newer syntax native.
func TestPipeline(t *testing.T) {
	const source = `
async function* generate() { yield 1; }
async function assign(x) { x ??= await Promise.resolve(2); return x; }
function dispose() { using resource = { [Symbol.dispose]() {} }; }
globalThis.result = [/a/d, /[\p{ASCII}&&\p{Letter}]/v, generate, assign, dispose];
`
	transform := TransformOptions(api.LoaderJS, "backend.js")
	build := api.BuildOptions{Stdin: &api.StdinOptions{Contents: source, Loader: api.LoaderJS}, Bundle: true, Write: false}
	Apply(&build)
	if !maps.Equal(transform.Supported, build.Supported) {
		t.Fatal("bundle and script transforms selected different profiles")
	}
	for _, name := range []string{"decorators", "dynamic-import", "import-meta", "top-level-await"} {
		if supported, ok := build.Supported[name]; !ok || supported {
			t.Errorf("shared script constraint %q was lost", name)
		}
	}

	result := api.Build(build)
	if len(result.Errors) != 0 {
		t.Fatal(result.Errors)
	}
	code := string(result.OutputFiles[0].Contents)
	for _, syntax := range []string{"async function*", "??=", "using resource", "/a/d", `/[\p{ASCII}&&\p{Letter}]/v`} {
		if !strings.Contains(code, syntax) {
			t.Errorf("output lowered %q", syntax)
		}
	}
	transformed := api.Transform(source, transform)
	if len(transformed.Errors) != 0 {
		t.Fatal(transformed.Errors)
	}
	if !strings.Contains(string(transformed.Code), "??=") {
		t.Error("script output lowered logical assignment")
	}
}

// TestThenableDescriptor: Finish leaves then methods as data properties.
func TestThenableDescriptor(t *testing.T) {
	const source = `Object.prototype.hasOwnProperty.call(Object.getOwnPropertyDescriptor({ then(resolve) { resolve(1); } }, "then"), "value");`
	code := Finish(source)
	if code != source {
		t.Fatal("rewrote the then method")
	}
	vm := jsvm.New()
	value, err := vm.RunString(code)
	if err != nil {
		t.Fatal(err)
	}
	if !value.ToBoolean() {
		t.Error("then is not a data property")
	}
}

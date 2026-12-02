// Package gojatarget configures esbuild and source fixups for scripts
// executed by Oganesson's embedded JavaScript engine (Ekuma). The package
// keeps its Goja-era name.
package gojatarget

import "github.com/evanw/esbuild/pkg/api"

// TransformOptions returns esbuild transform options for the engine.
func TransformOptions(loader api.Loader, sourcefile string) api.TransformOptions {
	return api.TransformOptions{
		Loader:     loader,
		Target:     Target,
		Supported:  supported(),
		Charset:    Charset,
		Sourcefile: sourcefile,
	}
}

// Target is the esbuild language target. Ekuma implements the current
// language, so only the constraints in supported are lowered.
const Target = api.ESNext

func supported() map[string]bool {
	return map[string]bool{
		// Keep esbuild's decorator lowering consistent with the build tools.
		"decorators": false,
		// Scripts run through Oganesson's module loader, not as ES modules.
		"dynamic-import":  false,
		"import-meta":     false,
		"top-level-await": false,
	}
}

// Charset keeps esbuild's output in UTF-8 rather than ASCII escapes, so
// bundles keep their string literals as written.
const Charset = api.CharsetUTF8

// Apply sets the engine profile on build options.
func Apply(o *api.BuildOptions) {
	o.Target = Target
	o.Supported = supported()
	o.Charset = Charset
	o.Platform = api.PlatformNeutral
	if o.Format == api.FormatDefault {
		o.Format = api.FormatIIFE
	}
}

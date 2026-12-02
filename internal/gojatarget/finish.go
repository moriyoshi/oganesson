package gojatarget

import (
	"regexp"
	"strings"
)

// Finish applies post-esbuild fixups to engine-bound code.
func Finish(code string) string {
	// Published packages can ship async generators that an earlier build
	// already lowered.
	return LoweredAsyncIteratorPrototype(code)
}

// loweredAsyncGenProto matches the lowered form of
// Object.getPrototypeOf(async function* () {}).prototype, the first step
// of the idiom that reaches %AsyncIteratorPrototype%
// (Object.getPrototypeOf(<that>); whatwg-url's, which MongoDB's driver
// loads). Lowered, the async generator function is a plain function, so the
// expression is Function.prototype.prototype (undefined) and the outer
// call throws.
// Whitespace and comments may surround the function (@sec-ant/readable-stream
// has /* istanbul ignore next */ there).
var loweredAsyncGenProto = regexp.MustCompile(`Object\.getPrototypeOf\(\s*(?:/\*[^*]*\*+(?:[^/*][^*]*\*+)*/\s*)*function\s*\(\)\s*\{\s*return __asyncGenerator\(this, null, function\*\s*\(\)\s*\{\s*\}\);\s*\}\s*\)\.prototype`)

// LoweredAsyncIteratorPrototype makes that expression an object whose
// prototype is an async iterator prototype (its [Symbol.asyncIterator]
// returns this), as %AsyncGeneratorPrototype% is.
func LoweredAsyncIteratorPrototype(code string) string {
	if !strings.Contains(code, "return __asyncGenerator(this, null, function*") {
		return code
	}
	return loweredAsyncGenProto.ReplaceAllLiteralString(code, `Object.create({ [Symbol.asyncIterator]() { return this; } })`)
}

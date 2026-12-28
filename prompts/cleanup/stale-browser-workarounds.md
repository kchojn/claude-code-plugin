# Stale browser workarounds

Use when the set of supported browsers has moved on and the code still carries polyfills, prefixes and fallback paths
written for the old ones.

```
Find every workaround in this codebase that exists to support older browsers: polyfills, vendor prefixes, feature detection with a fallback path, user-agent checks, CSS hacks and transpile targets. For each one, check whether it is still needed. Hold it against the browsers this project supports now (its browserslist, build target or written support policy; ask me if none exists) and against current compatibility data, not memory. Remove the ones that are no longer needed. Keep the rest, each with a comment that names the browser and version that still needs it. List both groups with file and line, then run the build and the tests.
```

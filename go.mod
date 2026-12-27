module github.com/onembyte/kolkrabbi

go 1.25.0

// What a release is built with, and every check runs on. The line above is the oldest that can
// build kolk from its source.
toolchain go1.26.12

require (
	golang.org/x/sys v0.47.0
	golang.org/x/term v0.45.0
)

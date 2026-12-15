//go:build go1.7
// +build go1.7

package profile

import "runtime/trace"

var (
	startTrace = trace.Start
	stopTrace  = trace.Stop
)

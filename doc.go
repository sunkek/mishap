// Package mishap gives Go errors typed codes, so callers can route, match and
// log errors without parsing strings.
//
// [New] creates an error with a message and a [Code]. [Wrap] adds context to any
// error and inherits the code from the first *[Err] in the cause chain, also
// through fmt.Errorf("%w") wrappers. Because [Code] implements error, the
// standard library matches codes anywhere in a chain:
//
//	if errors.Is(err, mishap.CodeNotFound) {
//		// respond with 404
//	}
//
// Built-in codes cover common HTTP and gRPC situations; define your own with
// mishap.Code("OVERHEAT"). The package uses only the standard library and
// records no stack traces.
package mishap

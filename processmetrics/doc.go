// Package processmetrics samples CPU and memory usage for one operating-system
// process. It deliberately has no telemetry or application-protocol dependency.
//
// A sampler reports CPU percentage over a bounded interval, resident memory in
// bytes, memory percentage, PID, and a UTC timestamp. It does not follow child
// processes or collect command lines, environments, usernames, open files, or
// network connections.
//
// Usage:
//
//	sampler, err := processmetrics.New(pid, 500*time.Millisecond)
//	sample, err := sampler.Sample(ctx)
package processmetrics

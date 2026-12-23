# processmetrics

Cross-platform CPU and memory sampling for one operating-system process.
`processmetrics` returns process resource data without coupling callers to OTEL,
Roost, or an application-specific protocol.

Part of [`github.com/guionardo/go`](../README.md) · API reference:
[pkg.go.dev](https://pkg.go.dev/github.com/guionardo/go/processmetrics)

## Install

```bash
go get github.com/guionardo/go/processmetrics
```

## Usage

```go
sampler, err := processmetrics.New(pid, 500*time.Millisecond)
if err != nil {
    return err
}

sample, err := sampler.Sample(ctx)
if err != nil {
    return err
}

fmt.Println(sample.CPUPercent, sample.MemoryBytes)
```

`CPUPercent` is measured over the configured interval. `MemoryBytes` is the
resident set size (RSS), and `MemoryPercent` is the process share of total host
RAM. `Timestamp` is recorded in UTC.

## API

```go
type Sample struct {
    PID           int32
    CPUPercent    float64
    MemoryBytes   uint64
    MemoryPercent float32
    Timestamp     time.Time
}

func New(pid int32, interval time.Duration) (*Sampler, error)
func (s *Sampler) Sample(ctx context.Context) (Sample, error)
```

Non-positive intervals use a 500 ms default. A sampler represents one process
only and does not follow child processes. A supervisor that owns a process tree
should create samplers for the relevant PIDs and aggregate the results.

The package reads only CPU and memory counters. It does not collect command
lines, environment variables, usernames, open files, or network connections.

## Supported platforms

The package uses `gopsutil/v4` and is intended for Linux, macOS, and Windows.
Platform-specific access failures are returned by `Sample` rather than being
converted into zero-valued metrics.

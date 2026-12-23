package processmetrics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

const defaultInterval = 500 * time.Millisecond

// Sample is a point-in-time resource sample for one process.
//
// CPUPercent is normalized the same way as gopsutil's process CPU percentage.
// MemoryBytes is the resident set size (RSS), not virtual memory. The package
// does not collect command lines, environments, users, or other process data.
type Sample struct {
	PID           int32
	CPUPercent    float64
	MemoryBytes   uint64
	MemoryPercent float32
	Timestamp     time.Time
}

// Sampler samples one process. It does not follow child processes; callers
// supervising a process tree should create one Sampler per relevant PID and
// aggregate the samples explicitly.
type Sampler struct {
	process  *process.Process
	interval time.Duration
}

// New creates a sampler for pid. A non-positive interval uses 500ms.
func New(pid int32, interval time.Duration) (*Sampler, error) {
	if pid < 1 {
		return nil, errors.New("processmetrics: pid must be positive")
	}
	if interval <= 0 {
		interval = defaultInterval
	}
	value, err := process.NewProcess(pid)
	if err != nil {
		return nil, fmt.Errorf("processmetrics: open process %d: %w", pid, err)
	}
	return &Sampler{process: value, interval: interval}, nil
}

// Sample returns the current CPU and memory usage. CPU sampling may wait for
// the configured interval. It returns an error if the process exits or the OS
// denies access to the process statistics.
func (s *Sampler) Sample(ctx context.Context) (Sample, error) {
	if s == nil || s.process == nil {
		return Sample{}, errors.New("processmetrics: nil sampler")
	}
	if err := ctx.Err(); err != nil {
		return Sample{}, err
	}
	cpuPercent, err := s.process.PercentWithContext(ctx, s.interval)
	if err != nil {
		return Sample{}, fmt.Errorf("processmetrics: cpu for %d: %w", s.process.Pid, err)
	}
	memory, err := s.process.MemoryInfoWithContext(ctx)
	if err != nil {
		return Sample{}, fmt.Errorf("processmetrics: memory for %d: %w", s.process.Pid, err)
	}
	memoryPercent, err := s.process.MemoryPercentWithContext(ctx)
	if err != nil {
		return Sample{}, fmt.Errorf("processmetrics: memory percentage for %d: %w", s.process.Pid, err)
	}
	return Sample{
		PID:           s.process.Pid,
		CPUPercent:    cpuPercent,
		MemoryBytes:   memory.RSS,
		MemoryPercent: memoryPercent,
		Timestamp:     time.Now().UTC(),
	}, nil
}

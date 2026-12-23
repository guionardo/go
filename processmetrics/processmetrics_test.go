package processmetrics

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSampleCurrentProcess(t *testing.T) {
	sampler, err := New(int32(os.Getpid()), time.Millisecond)
	require.NoError(t, err)

	sample, err := sampler.Sample(context.Background())
	require.NoError(t, err)
	require.Equal(t, int32(os.Getpid()), sample.PID)
	require.GreaterOrEqual(t, sample.CPUPercent, float64(0))
	require.Greater(t, sample.MemoryBytes, uint64(0))
	require.GreaterOrEqual(t, sample.MemoryPercent, float32(0))
	require.False(t, sample.Timestamp.IsZero())
}

func TestNewRejectsInvalidPID(t *testing.T) {
	_, err := New(0, time.Second)
	require.ErrorContains(t, err, "pid must be positive")
}

func TestNewUsesDefaultInterval(t *testing.T) {
	sampler, err := New(int32(os.Getpid()), 0)
	require.NoError(t, err)
	require.Equal(t, defaultInterval, sampler.interval)
}

func TestNilSamplerReturnsError(t *testing.T) {
	_, err := (*Sampler)(nil).Sample(context.Background())
	require.ErrorContains(t, err, "nil sampler")
}

func TestSampleHonorsCancelledContext(t *testing.T) {
	sampler, err := New(int32(os.Getpid()), time.Millisecond)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = sampler.Sample(ctx)
	require.ErrorIs(t, err, context.Canceled)
}

package processmetrics_test

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/guionardo/go/processmetrics"
)

func ExampleNew() {
	sampler, err := processmetrics.New(int32(os.Getpid()), time.Millisecond)
	if err != nil {
		return
	}
	sample, err := sampler.Sample(context.Background())
	if err != nil {
		return
	}
	fmt.Printf("sampled pid %d with %d resident bytes\n", sample.PID, sample.MemoryBytes)
}

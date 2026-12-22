package generator

import (
	"fmt"
	"io"
	"os"
	"time"
)

type generationProfile struct {
	enabled     bool
	out         io.Writer
	startedAt   time.Time
	rendering   time.Duration
	postprocess time.Duration
}

func newGenerationProfile(enabled bool, out io.Writer) generationProfile {
	if out == nil {
		out = os.Stderr
	}
	return generationProfile{
		enabled:   enabled,
		out:       out,
		startedAt: time.Now(),
	}
}

func (p *generationProfile) print() {
	if !p.enabled {
		return
	}
	total := time.Since(p.startedAt)
	fmt.Fprintf(
		p.out,
		"[profile] total=%s render=%s postprocess=%s\n",
		total.Truncate(time.Microsecond),
		p.rendering.Truncate(time.Microsecond),
		p.postprocess.Truncate(time.Microsecond),
	)
}

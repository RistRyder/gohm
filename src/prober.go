package gohm

import (
	"time"

	"github.com/cockroachdb/errors"
	probing "github.com/prometheus-community/pro-bing"
)

const (
	maximumPings  = -1
	probeDuration = 10 * time.Second
)

type Prober struct {
	pinger *probing.Pinger
}

func NewProber(host string, usePriveleged bool) (*Prober, error) {
	pinger, pingerErr := probing.NewPinger(host)
	if pingerErr != nil {
		return nil, errors.Wrap(pingerErr, "failed to initialize probe")
	}

	pinger.Count = maximumPings
	pinger.Timeout = probeDuration
	pinger.SetPrivileged(usePriveleged)

	return &Prober{
		pinger: pinger,
	}, nil
}

func (p *Prober) Probe() (*probing.Statistics, error) {
	runErr := p.pinger.Run()
	if runErr != nil {
		return nil, runErr
	}

	return p.pinger.Statistics(), nil
}

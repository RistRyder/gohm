package main

import (
	"context"
	"log"
	"sync"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

type Monitor struct {
	cancel        context.CancelFunc
	ctx           context.Context
	hosts         map[string]bool
	probeInterval time.Duration
	updateChannel chan *probing.Statistics
	usePriveleged bool
}

func (m *Monitor) runHostMonitor() {
	for {
		var waitGroup sync.WaitGroup

		for host, _ := range m.hosts {
			waitGroup.Add(1)

			go func() {
				defer waitGroup.Done()

				prober, proberErr := NewProber(host, m.usePriveleged)
				if proberErr != nil {
					log.Printf("failed to watch host %s: %v\n", host, proberErr)

					return
				}

				statistics, probeErr := prober.Probe()
				if probeErr != nil {
					log.Printf("failed to probe host %s: %v\n", host, probeErr)

					return
				}

				select {
				case m.updateChannel <- statistics:
				default:
					log.Printf("no receiver for statistics update for host %s\n", host)
				}
			}()
		}

		waitGroup.Wait()

		select {
		case <-m.ctx.Done():
			log.Println("stopping monitoring...")
			return
		case <-time.After(m.probeInterval):
			log.Println("finished waiting, continuing next probe...")
		}
	}
}

func NewMonitor(probeInterval time.Duration, usePriveleged bool) (*Monitor, error) {
	return &Monitor{
		probeInterval: probeInterval,
		hosts:         make(map[string]bool),
		updateChannel: make(chan *probing.Statistics, 32),
		usePriveleged: usePriveleged,
	}, nil
}

func (m *Monitor) Start() {
	if m.cancel != nil {
		return
	}

	m.ctx, m.cancel = context.WithCancel(context.Background())

	go m.runHostMonitor()
}

func (m *Monitor) Stop() {
	if m.cancel == nil {
		return
	}

	defer m.cancel()

	m.cancel = nil
	m.ctx = nil
}

func (m *Monitor) UnwatchHost(host string) {
	delete(m.hosts, host)
}

func (m *Monitor) UpdateChannel() <-chan *probing.Statistics {
	return m.updateChannel
}

func (m *Monitor) WatchHost(host string) {
	if _, ok := m.hosts[host]; ok {
		return
	}

	m.hosts[host] = true
}

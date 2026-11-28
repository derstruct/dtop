// The monitor turns host readings into live page state.
// One goroutine samples the host every second and publishes each reading into
// a single doors.Source shared by every open page.
// *monitor provides a view over this source, where each displayed value is
// derived into its own beam. A beam fires only when its value changes, so a
// tick re-renders just the fragments whose numbers moved.

package main

import (
	"context"
	"slices"
	"time"

	"github.com/doors-dev/doors"
)

// rates pairs the two network numbers so the page binds them as one value.
type rates struct{ Down, Up string }

func (m Metrics) rates() rates {
	return rates{m.Down, m.Up}
}

// monitor is one Metrics reading split into the narrow values the page binds.
// A tick that only moves the CPU number re-renders one line; the disk line can
// sit still for minutes.
type monitor struct {
	source doors.Source[Metrics]

	Host           string
	CPU, RAM, Disk doors.Beam[int]
	Net            doors.Beam[rates]
	Processes      doors.Beam[[]Process]
}

// newMonitor takes the first reading, derives the beams the page binds and
// starts collecting. The collector stops when ctx is done.
func newMonitor(ctx context.Context, every time.Duration) *monitor {
	first := collectMetrics()

	// Metrics holds a slice, so it cannot use ==. A nil comparator lets every
	// reading propagate, and the derived beams decide what actually re-renders.
	source := doors.NewSourceEqual(first, nil)

	// Derive the specific values the page shows, to minimize the update area:
	// a reading only re-renders the fragments whose own value changed.
	mon := &monitor{
		source: source,
		Host:   first.Host,
		CPU: doors.DeriveBeam(source, func(m Metrics) int {
			return m.CPU.Value
		}),
		RAM: doors.DeriveBeam(source, func(m Metrics) int {
			return m.RAM.Value
		}),
		Disk: doors.DeriveBeam(source, func(m Metrics) int {
			return m.Disk.Value
		}),
		Net: doors.DeriveBeam(source, func(m Metrics) rates {
			return m.rates()
		}),
		Processes: doors.DeriveBeamEqual(source,
			func(m Metrics) []Process {
				return m.Processes
			},
			func(prev, next []Process) bool {
				return slices.Equal(prev, next)
			},
		),
	}

	go mon.collect(ctx, every)
	return mon
}

// collect is the original's /events loop, minus the connection: it runs once
// for the whole process instead of once per browser.
func (m *monitor) collect(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.source.Update(ctx, collectMetrics())
		}
	}
}

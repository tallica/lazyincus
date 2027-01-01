package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/i18n"
	"github.com/tallica/lazyincus/pkg/presentation"
)

const (
	// remoteTopPollInterval is how often the Top tab re-reads the server's
	// metrics, rating each instance's CPU against the sample before. Incus caches
	// metrics for 8s; match incus top's 10s minimum so samples can advance.
	remoteTopPollInterval = 10 * time.Second

	// remoteStoragePollInterval is how often the Storage Pools tab re-reads
	// the pools and their space usage.
	remoteStoragePollInterval = 5 * time.Second

	// monitorFlushInterval coalesces a burst of events into one redraw.
	monitorFlushInterval = 250 * time.Millisecond

	// monitorLinesKept is how many event lines the Monitor tab remembers.
	monitorLinesKept = 500
)

// errMonitorClosed is a monitor stream that ended without saying why.
var errMonitorClosed = errors.New("stream closed")

// remoteTabCommand is the command the Remotes panel's tabs read the selected
// remote through, resolved on the loop: the session's own when the cursor is
// on it, errConnecting while a switch to that remote is in flight, or the
// cached connection to any other remote, which the first ask starts dialling
// in the background. A nil command with a nil error is no selection.
func (m *Model) remoteTabCommand() (*commands.IncusCommand, error) {
	r := m.remoteList.selected()
	if r == nil {
		return nil, nil
	}

	if r.Name == m.switchingRemote {
		return nil, errConnecting
	}

	if r.Name == m.failedRemote {
		return nil, m.failedRemoteErr
	}

	return m.commandFor(r.Name)
}

// remoteTabUnavailable is the task a tab runs when the selected remote has no
// command to read: a static word on why.
func (m *Model) remoteTabUnavailable(err error) mainTaskFunc {
	tr := m.tr

	return renderString(func() string { return remoteTabError(err, tr) })
}

func remoteTabError(err error, tr *i18n.TranslationSet) string {
	switch {
	case err == nil:
		return tr.NothingToDisplay
	case errors.Is(err, errConnecting):
		return tr.ConnectingStatus + "…"
	default:
		return err.Error()
	}
}

// remoteTopTask polls the selected remote's server-wide metrics, rating each
// instance's CPU against the previous sample once there is one.
func (m *Model) remoteTopTask() mainTaskFunc {
	command, err := m.remoteTabCommand()
	if command == nil || err != nil {
		return m.remoteTabUnavailable(err)
	}
	tr := m.tr

	var previous map[string]float64
	var sampledAt time.Time

	return tickerTask(remoteTopPollInterval, func() string {
		top, err := command.GetTop()
		if err != nil {
			return err.Error()
		}

		now := time.Now()
		rates := map[string]float64{}
		if previous != nil {
			if elapsed := now.Sub(sampledAt).Seconds(); elapsed > 0 {
				for _, item := range top.Instances {
					if before, ok := previous[item.Key()]; ok && item.CPUSeconds >= before {
						rates[item.Key()] = (item.CPUSeconds - before) / elapsed * 100
					}
				}
			}
		}

		previous, sampledAt = make(map[string]float64, len(top.Instances)), now
		for _, item := range top.Instances {
			previous[item.Key()] = item.CPUSeconds
		}

		return presentation.ServerTop(top, rates, tr)
	})
}

// remoteMonitorTask streams the selected remote's events as `incus monitor
// --all-projects` does, coalescing a burst into one redraw and reopening a
// dropped stream on the event stream's backoff.
func (m *Model) remoteMonitorTask() mainTaskFunc {
	command, err := m.remoteTabCommand()
	if command == nil || err != nil {
		return m.remoteTabUnavailable(err)
	}
	tr := m.tr

	return func(ctx context.Context, w *mainWriter) {
		w.clear()

		var lines []string
		notice := tr.MonitorWaiting
		retry := time.Duration(0)
		dirty := true

		flush := func() {
			if !dirty {
				return
			}
			dirty = false

			body := strings.Join(lines, "\n")
			if notice != "" {
				if body != "" {
					body += "\n\n"
				}
				body += notice
			}
			w.rerender(body)
		}
		flush()

		for {
			events := make(chan commands.MonitorEvent, 64)
			reopened := make(chan struct{}, 1)
			done := make(chan error, 1)

			dialedAt := time.Now()
			go func() {
				done <- command.ListenMonitor(ctx, func() {
					select {
					case reopened <- struct{}{}:
					default:
					}
				}, func(ev commands.MonitorEvent) {
					select {
					case events <- ev:
					case <-ctx.Done():
					}
				})
			}()

			ticker := time.NewTicker(monitorFlushInterval)
			dropped := false
			for !dropped {
				select {
				case <-ctx.Done():
					ticker.Stop()
					return
				case <-reopened:
					retry = 0
					notice = ""
					if len(lines) == 0 {
						notice = tr.MonitorWaiting
					}
					dirty = true
				case ev := <-events:
					if notice == tr.MonitorWaiting {
						notice = ""
					}
					lines = append(lines, presentation.FormatMonitorEvent(ev))
					if len(lines) > monitorLinesKept {
						lines = lines[len(lines)-monitorLinesKept:]
					}
					dirty = true
				case <-ticker.C:
					flush()
				case err := <-done:
					dropped = true
					ticker.Stop()
					if ctx.Err() != nil {
						return
					}
					if err == nil {
						err = errMonitorClosed
					}
					retry = nextRetry(retry, time.Since(dialedAt))
					notice = fmt.Sprintf(tr.MonitorDisconnected, err)
					dirty = true
					flush()
				}
			}

			// Back off before redialling, unless the task is cancelled meanwhile.
			select {
			case <-ctx.Done():
				return
			case <-time.After(retry):
			}
		}
	}
}

// remoteStorageTask polls the selected remote's storage pools and their space
// usage, as `incus storage list` does.
func (m *Model) remoteStorageTask() mainTaskFunc {
	command, err := m.remoteTabCommand()
	if command == nil || err != nil {
		return m.remoteTabUnavailable(err)
	}
	tr := m.tr

	return tickerTask(remoteStoragePollInterval, func() string {
		pools, err := command.GetStoragePools()
		if err != nil {
			return err.Error()
		}

		return presentation.StoragePools(pools, tr)
	})
}

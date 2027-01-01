package commands

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	incus "github.com/lxc/incus/v7/client"
	"github.com/lxc/incus/v7/shared/api"
)

// MonitorEvent is one entry from `incus monitor --all-projects`, normalized
// across lifecycle, operation and logging messages.
type MonitorEvent struct {
	Timestamp time.Time
	Type      string
	Project   string
	Location  string

	// Lifecycle
	Action    string
	Source    string
	Requestor string

	// Operation
	OperationID string
	Class       string
	Description string
	StatusCode  api.StatusCode
	Status      string
	Target      string
	Progress    string
	Err         string

	// Logging / network-acl
	Level   string
	Message string
	Context string
}

// ListenMonitor streams every event across all projects on c's daemon until
// ctx is cancelled or the stream drops.
func (c *IncusCommand) ListenMonitor(ctx context.Context, opened func(), handle func(MonitorEvent)) error {
	client := c.scope().base.UseProject("")

	type dial struct {
		listener EventListener
		err      error
	}

	dialed := make(chan dial, 1)
	go func() {
		listener, err := listenAllEvents(client)
		dialed <- dial{listener, err}
	}()

	var listener EventListener
	select {
	case <-ctx.Done():
		go func() {
			if late := <-dialed; late.err == nil {
				late.listener.Disconnect()
			}
		}()
		return nil
	case res := <-dialed:
		if res.err != nil {
			return res.err
		}
		listener = res.listener
	}

	events := listener.AddChannel(nil, 0)
	if ctx.Err() != nil {
		listener.Disconnect()
		return nil
	}

	if opened != nil {
		opened()
	}

	for {
		select {
		case <-ctx.Done():
			listener.Disconnect()
			return nil
		case event, ok := <-events:
			if !ok {
				return listener.Wait()
			}

			if parsed, ok := ParseMonitorEvent(event); ok {
				handle(parsed)
			}
		}
	}
}

func listenAllEvents(client incus.InstanceServer) (EventListener, error) {
	if source, ok := client.(eventSource); ok {
		return source.Listen(true, nil)
	}

	return client.GetEventsAllProjects()
}

// ParseMonitorEvent decodes an api.Event into a MonitorEvent, omitting token
// operations whose metadata holds join secrets.
func ParseMonitorEvent(event api.Event) (MonitorEvent, bool) {
	ts := event.Timestamp
	if ts.IsZero() {
		ts = time.Now()
	}

	out := MonitorEvent{
		Timestamp: ts,
		Type:      event.Type,
		Project:   event.Project,
		Location:  event.Location,
	}

	switch event.Type {
	case api.EventTypeLifecycle:
		var lc api.EventLifecycle
		if json.Unmarshal(event.Metadata, &lc) != nil {
			return MonitorEvent{}, false
		}

		out.Project = cmp.Or(out.Project, lc.Project, api.ProjectDefaultName)
		out.Action = lc.Action
		out.Source = monitorResource(lc.Source)
		if lc.Requestor != nil {
			who := strings.Trim(lc.Requestor.Protocol+"/"+lc.Requestor.Username, "/")
			if lc.Requestor.Address != "" {
				who = strings.TrimSpace(who + " (" + lc.Requestor.Address + ")")
			}
			out.Requestor = who
		}
		return out, true

	case api.EventTypeOperation:
		var raw api.Operation
		if json.Unmarshal(event.Metadata, &raw) != nil {
			return MonitorEvent{}, false
		}

		op := &Operation{Operation: raw, Project: operationProject(raw, cmp.Or(out.Project, api.ProjectDefaultName))}
		if op.IsToken() {
			return MonitorEvent{}, false
		}

		out.Project = op.Project
		out.OperationID = raw.ID
		out.Class = raw.Class
		out.Description = raw.Description
		out.StatusCode = raw.StatusCode
		out.Status = op.Status()
		out.Target = op.Target()
		out.Progress = op.Progress()
		out.Err = raw.Err
		out.Location = cmp.Or(out.Location, raw.Location)
		return out, true

	case api.EventTypeLogging, api.EventTypeNetworkACL:
		var logEv api.EventLogging
		if json.Unmarshal(event.Metadata, &logEv) != nil {
			return MonitorEvent{}, false
		}

		lvl := strings.ToLower(logEv.Level)
		if lvl == "dbug" {
			lvl = "debug"
		}
		out.Level = cmp.Or(lvl, "info")
		out.Message = logEv.Message
		out.Context = formatLogContext(logEv.Context)
		return out, true

	default:
		out.Message = strings.TrimSpace(string(event.Metadata))
		return out, out.Type != "" || out.Message != ""
	}
}

func formatLogContext(ctx map[string]string) string {
	if len(ctx) == 0 {
		return ""
	}

	keys := make([]string, 0, len(ctx))
	for k, v := range ctx {
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	pairs := make([]string, len(keys))
	for i, k := range keys {
		pairs[i] = fmt.Sprintf("%s=%s", k, ctx[k])
	}

	return strings.Join(pairs, " ")
}

func monitorResource(raw string) string {
	if raw == "" {
		return ""
	}

	path, _, _ := strings.Cut(raw, "?")
	trimmed := strings.TrimPrefix(path, "/1.0/")
	if trimmed == path || trimmed == "" {
		return raw
	}

	kind, rest, ok := strings.Cut(trimmed, "/")
	if !ok || rest == "" {
		return trimmed
	}

	if unescaped, err := url.PathUnescape(rest); err == nil {
		rest = unescaped
	}

	// "/1.0/storage-pools/default/volumes/custom/data" -> "volume default/data"
	if kind == "storage-pools" {
		if pool, afterPool, hasMore := strings.Cut(rest, "/volumes/"); hasMore {
			_, volName, hasVol := strings.Cut(afterPool, "/")
			if hasVol {
				return "volume " + pool + "/" + volName
			}
		}
		return "pool " + rest
	}

	singular := strings.TrimSuffix(strings.ReplaceAll(kind, "-", " "), "s")

	return singular + " " + rest
}

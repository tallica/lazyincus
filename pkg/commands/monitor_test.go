package commands

import (
	"encoding/json"
	"testing"

	"github.com/lxc/incus/v7/shared/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tallica/lazyincus/pkg/commands/incustest"
)

func monitorEvent(t *testing.T, kind string, metadata any) api.Event {
	t.Helper()

	data, err := json.Marshal(metadata)
	require.NoError(t, err)

	return api.Event{Type: kind, Metadata: data}
}

// A token operation's metadata holds the secret a cluster member or client joins with.
func TestParseMonitorEventLeavesOutTokens(t *testing.T) {
	token := api.Operation{ID: "1", Class: "token", Description: "Executing operation", Metadata: map[string]any{"secret": "s3cret"}}
	_, ok := ParseMonitorEvent(monitorEvent(t, api.EventTypeOperation, token))
	assert.False(t, ok)

	token.Class = "task"
	_, ok = ParseMonitorEvent(monitorEvent(t, api.EventTypeOperation, token))
	assert.True(t, ok)
}

func TestParseMonitorEventReadsAnOperation(t *testing.T) {
	event := incustest.Operation("prod", "1", "Starting instance", api.Failure, "web")

	got, ok := ParseMonitorEvent(event)
	require.True(t, ok)
	assert.Equal(t, "prod", got.Project)
	assert.Equal(t, "Starting instance", got.Description)
	assert.Equal(t, "failure", got.Status)
	assert.Equal(t, "web", got.Target)
	assert.False(t, got.Timestamp.IsZero(), "an event without a time gets now")
}

func TestParseMonitorEventReadsALifecycle(t *testing.T) {
	got, ok := ParseMonitorEvent(monitorEvent(t, api.EventTypeLifecycle, api.EventLifecycle{
		Action: "instance-started", Source: "/1.0/instances/web?project=prod", Project: "prod",
		Requestor: &api.EventLifecycleRequestor{Username: "me", Protocol: "tls", Address: "192.0.2.1:5000"},
	}))

	require.True(t, ok)
	assert.Equal(t, "prod", got.Project)
	assert.Equal(t, "instance web", got.Source)
	assert.Equal(t, "tls/me (192.0.2.1:5000)", got.Requestor)
}

func TestParseMonitorEventReadsALog(t *testing.T) {
	got, ok := ParseMonitorEvent(monitorEvent(t, api.EventTypeLogging, api.EventLogging{
		Level: "dbug", Message: "Handling API request", Context: map[string]string{"url": "/1.0", "ip": "@", "empty": ""},
	}))

	require.True(t, ok)
	assert.Equal(t, "debug", got.Level)
	assert.Equal(t, "ip=@ url=/1.0", got.Context)
}

func TestParseMonitorEventSkipsWhatItCantRead(t *testing.T) {
	for _, kind := range []string{api.EventTypeLifecycle, api.EventTypeOperation, api.EventTypeLogging} {
		_, ok := ParseMonitorEvent(api.Event{Type: kind, Metadata: []byte("not json")})
		assert.False(t, ok, kind)
	}
}

func TestMonitorResource(t *testing.T) {
	for raw, want := range map[string]string{
		"":                                   "",
		"/1.0/instances/web?project=x":       "instance web",
		"/1.0/instances/web/snapshots/a%20b": "instance web/snapshots/a b",
		"/1.0/network-acls/web":              "network acl web",
		"/1.0/storage-pools/default":         "pool default",
		"/1.0/storage-pools/default/volumes/custom/data": "volume default/data",
		"elsewhere": "elsewhere",
	} {
		assert.Equal(t, want, monitorResource(raw), raw)
	}
}

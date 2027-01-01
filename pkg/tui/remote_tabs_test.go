package tui

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/lxc/incus/v7/shared/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tallica/lazyincus/pkg/commands/incustest"
)

// The Remotes panel's tabs cycle through the server-wide panels, each reading
// the selected remote.
func TestRemoteTabsCycleThroughTheServerPanels(t *testing.T) {
	m := start(t, options{}, 140, 40)

	press(m, "0")
	require.Equal(t, "remotes", m.currentView())
	assert.Contains(t, strings.Join(screen(m), "\n"), "Name:")

	press(m, "]")
	text := strings.Join(screen(m), "\n")
	assert.Contains(t, text, "Info - Top - Monitor - Storage Pools")
	assert.Contains(t, text, "PROJECT", "the Top tab renders the server's table")
	assert.Contains(t, text, "web")

	press(m, "]")
	assert.Contains(t, strings.Join(screen(m), "\n"), "Waiting for events…")

	press(m, "]")
	assert.Contains(t, strings.Join(screen(m), "\n"), "No storage pools")

	press(m, "]")
	assert.Contains(t, strings.Join(screen(m), "\n"), "Name:", "the tabs wrap")
}

func TestRemoteTopPollIntervalExceedsMetricsCache(t *testing.T) {
	const incusMetricsCache = 8 * time.Second

	assert.Greater(t, remoteTopPollInterval, incusMetricsCache)
}

// The Top tab reads the server's metrics and resources, as `incus top` does.
func TestRemoteTopTabReadsTheServersMetrics(t *testing.T) {
	server := incustest.New(incustest.Server{
		Version: "7.4",
		Resources: &api.Resources{
			CPU:    api.ResourcesCPU{Total: 8, Architecture: "x86_64"},
			Memory: api.ResourcesMemory{Total: 16 << 30, Used: 4 << 30},
			Load:   api.ResourcesLoad{Average1Min: 0.5, Average5Min: 0.4, Average10Min: 0.3},
		},
		Metrics: strings.Join([]string{
			`incus_cpu_seconds_total{name="web",project="default",type="container",mode="user"} 12.5`,
			`incus_cpu_seconds_total{name="web",project="default",type="container",mode="idle"} 100`,
			`incus_memory_MemTotal_bytes{name="web",project="default",type="container"} 1073741824`,
			`incus_memory_MemAvailable_bytes{name="web",project="default",type="container"} 536870912`,
			`incus_procs_total{name="web",project="default",type="container"} 12`,
		}, "\n"),
	})
	m := start(t, options{server: server}, 140, 40)

	press(m, "0", "]")
	text := strings.Join(screen(m), "\n")
	assert.Contains(t, text, "Host CPU:")
	assert.Contains(t, text, "8 threads (x86_64)")
	assert.Contains(t, text, "Host memory:")
	assert.Contains(t, text, "web")
	assert.Contains(t, text, "12.50s", "the idle mode is left out of the CPU seconds")
	assert.Contains(t, text, "512.00MiB", "MemTotal less MemAvailable")
}

// The Storage Pools tab lists the server's pools with their space usage.
func TestRemoteStorageTabListsThePools(t *testing.T) {
	server := incustest.New(incustest.Server{
		Version: "7.4",
		Pools: []api.StoragePool{
			{Name: "default", Driver: "dir", Status: "Created"},
			{Name: "fast", Driver: "zfs", Status: "Created"},
		},
		PoolSpace: map[string]api.ResourcesStoragePoolSpace{
			"default": {Used: 1 << 30, Total: 4 << 30},
		},
	})
	m := start(t, options{server: server}, 140, 40)

	press(m, "0", "]", "]", "]")
	text := strings.Join(screen(m), "\n")
	assert.Contains(t, text, "NAME")
	assert.Contains(t, text, "default")
	assert.Contains(t, text, "fast")
	assert.Contains(t, text, "zfs")
	assert.Contains(t, text, "25%", "default's space usage")
}

// The Monitor tab streams the selected remote's events until cancelled.
func TestRemoteMonitorTabStreamsEvents(t *testing.T) {
	server := incustest.New(incustest.Server{Version: "7.4"})
	m := start(t, options{server: server}, 140, 40)
	press(m, "0")

	task := m.remoteMonitorTask()
	ctx, cancel := context.WithCancel(context.Background())

	var mutex sync.Mutex
	var writes []string
	w := &mainWriter{generation: 1, send: func(msg tea.Msg) {
		if write, ok := msg.(mainWriteMsg); ok {
			mutex.Lock()
			writes = append(writes, write.content)
			mutex.Unlock()
		}
	}}
	lastWrite := func() string {
		mutex.Lock()
		defer mutex.Unlock()
		if len(writes) == 0 {
			return ""
		}
		return writes[len(writes)-1]
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		task(ctx, w)
	}()

	require.Eventually(t, func() bool {
		return strings.Contains(lastWrite(), "Waiting for events…")
	}, 2*time.Second, 10*time.Millisecond, "the tab says it is waiting while the stream opens")

	server.Emit(incustest.Lifecycle("default", "instance-started", "/1.0/instances/web"))
	require.Eventually(t, func() bool {
		return strings.Contains(lastWrite(), "instance-started")
	}, 2*time.Second, 10*time.Millisecond, "an event lands in the tab")

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the monitor task didn't stop once cancelled")
	}
}

// A dropped monitor stream says so and reopens on its own once the daemon is
// back.
func TestRemoteMonitorTabReopensADroppedStream(t *testing.T) {
	server := incustest.New(incustest.Server{Version: "7.4"})
	m := start(t, options{server: server}, 140, 40)
	press(m, "0")

	task := m.remoteMonitorTask()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mutex sync.Mutex
	var writes []string
	w := &mainWriter{generation: 1, send: func(msg tea.Msg) {
		if write, ok := msg.(mainWriteMsg); ok {
			mutex.Lock()
			writes = append(writes, write.content)
			mutex.Unlock()
		}
	}}
	lastWrite := func() string {
		mutex.Lock()
		defer mutex.Unlock()
		if len(writes) == 0 {
			return ""
		}
		return writes[len(writes)-1]
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		task(ctx, w)
	}()

	require.Eventually(t, func() bool {
		return strings.Contains(lastWrite(), "Waiting for events…")
	}, 2*time.Second, 10*time.Millisecond)

	server.SetDown(true)
	require.Eventually(t, func() bool {
		return strings.Contains(lastWrite(), "Event stream disconnected")
	}, 2*time.Second, 10*time.Millisecond, "the drop is shown")

	server.SetDown(false)
	require.Eventually(t, func() bool {
		return server.Listening() > 0
	}, 5*time.Second, 10*time.Millisecond, "the stream reopens on its own")

	server.Emit(incustest.Lifecycle("default", "instance-started", "/1.0/instances/web"))
	require.Eventually(t, func() bool {
		return strings.Contains(lastWrite(), "instance-started")
	}, 2*time.Second, 10*time.Millisecond, "events flow again")

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the monitor task didn't stop once cancelled")
	}
}

// Info shows the connection and the scope, so it's drawn again when either
// changes; the other tabs carry on with what they've gathered.
func TestRemoteTabsOutliveADropAndAProjectSwitch(t *testing.T) {
	server := incustest.New(incustest.Server{Version: "7.4"})
	m := start(t, options{server: server}, 140, 40)
	press(m, "0")

	change := func() (restarted bool) {
		before := m.mainTask.generation
		server.SetDown(true)
		refreshNow(m)
		require.False(t, m.incus.IsConnected())
		m.incus.UseProject("default")
		m.Update(nil)
		restarted = m.mainTask.generation != before

		server.SetDown(false)
		m.incus.UseAllProjects()
		refreshNow(m)

		return restarted
	}

	assert.True(t, change(), "Info")
	for _, tab := range []string{"Top", "Monitor", "Storage Pools"} {
		press(m, "]")
		assert.False(t, change(), tab)
	}
}

func TestRemoteTabError(t *testing.T) {
	m := start(t, options{}, 90, 16)

	assert.Equal(t, m.tr.NothingToDisplay, remoteTabError(nil, m.tr))
	assert.Equal(t, "connecting…", remoteTabError(errConnecting, m.tr))
	assert.Equal(t, "boom", remoteTabError(errors.New("boom"), m.tr))
}

// On Remotes, right enters the main panel, whose arrows then walk its tabs,
// left off Info returning to the Remotes list and right stopping at the last.
func TestRemotesArrowsWalkTheMainTabs(t *testing.T) {
	m := start(t, options{}, 140, 40)

	press(m, "0")
	require.Equal(t, "remotes", m.currentView())
	p := m.panelNamed(remotesView)

	press(m, "right")
	assert.Equal(t, mainView, m.currentView(), "right off the list enters main")
	assert.Equal(t, remotesView, m.mainParent)
	assert.Equal(t, 0, p.mainTab, "at the current tab, Info")

	press(m, "right")
	assert.Equal(t, 1, p.mainTab, "right in main walks to Top")
	assert.Contains(t, strings.Join(screen(m), "\n"), "PROJECT")
	press(m, "l")
	assert.Equal(t, 2, p.mainTab, "l walks on with the arrows")

	press(m, "left")
	assert.Equal(t, 1, p.mainTab, "left walks back")
	press(m, "h")
	assert.Equal(t, 0, p.mainTab, "h walks back with the arrows")

	press(m, "left")
	assert.Equal(t, "remotes", m.currentView(), "left off Info returns to the Remotes list")
	assert.Equal(t, "", m.mainParent)
	assert.Equal(t, 0, p.mainTab, "the tab stays at Info, no wrap to Storage Pools")

	// Left off the list itself keeps the global previous-list.
	press(m, "left")
	assert.NotEqual(t, "remotes", m.currentView(), "left off the list moves to the previous list")

	press(m, "0", "right")
	require.Equal(t, mainView, m.currentView())
	press(m, "right", "right", "right")
	assert.Equal(t, 3, p.mainTab, "walked to Storage Pools")
	press(m, "right")
	assert.Equal(t, mainView, m.currentView(), "right stops at the last tab")
	assert.Equal(t, 3, p.mainTab)
}

// Everywhere else the arrows keep their old meaning: between lists, and
// scrolling main sideways when main wasn't entered from Remotes.
func TestRemotesArrowsLeaveTheOtherViewsAlone(t *testing.T) {
	m := start(t, options{}, 140, 40)

	require.Equal(t, "instances", m.currentView(), "startup focuses the first list under Remotes")
	press(m, "right")
	assert.NotEqual(t, "instances", m.currentView(), "elsewhere the arrows still change lists")

	press(m, "1", "enter")
	require.Equal(t, mainView, m.currentView())
	require.Equal(t, "instances", m.mainParent)
	press(m, "right", "l")
	assert.Equal(t, mainView, m.currentView())
	assert.Equal(t, 0, m.panelNamed(instancesView).mainTab, "main from Instances scrolls, not walks tabs")
}

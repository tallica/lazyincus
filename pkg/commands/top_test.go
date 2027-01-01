package commands

import (
	"strings"
	"testing"

	"github.com/lxc/incus/v7/shared/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tallica/lazyincus/pkg/commands/incustest"
)

func topCommand(server incustest.Server) *IncusCommand {
	return NewIncusCommandWithClient(NewDummyLog(), nil, nil, incustest.New(server), "fake")
}

func TestParseTopMetrics(t *testing.T) {
	raw := strings.Join([]string{
		`# TYPE incus_cpu_seconds_total counter`,
		`incus_cpu_seconds_total{cpu="0",mode="user",name="web",project="default",type="container"} 1.5`,
		`incus_cpu_seconds_total{cpu="1",mode="system",name="web",project="default",type="container"} 2e+00`,
		`incus_cpu_seconds_total{cpu="0",mode="idle",name="web",project="default",type="container"} 900`,
		`incus_memory_MemTotal_bytes{name="web",project="default",type="container"} 1000`,
		`incus_memory_MemAvailable_bytes{name="web",project="default",type="container"} 400`,
		`incus_filesystem_size_bytes{mountpoint="/",name="web",project="default",type="container"} 500`,
		`incus_filesystem_free_bytes{mountpoint="/",name="web",project="default",type="container"} 200`,
		`incus_filesystem_size_bytes{mountpoint="/data",name="web",project="default",type="container"} 9000`,
		`incus_procs_total{name="web",project="default",type="container"} 7`,
		`incus_procs_total{name="web",project="prod",type="virtual-machine"} 3`,
		`incus_uptime_seconds 12`,
	}, "\n")

	assert.Equal(t, []InstanceTop{
		{
			Project: "default", Name: "web", Type: "container", Location: "m1", CPUSeconds: 3.5, HasCPU: true,
			MemoryUsed: 600, MemoryTotal: 1000, DiskUsed: 300, DiskTotal: 500, Processes: 7,
		},
		{Project: "prod", Name: "web", Type: "virtual-machine", Location: "m1", Processes: 3},
	}, ParseTopMetrics(raw, "m1"))
}

// A client the metrics are refused to still gets its instances, the stopped left out.
func TestGetTopFallsBackToTheInstances(t *testing.T) {
	instance := func(name, status string, state *api.InstanceState) api.InstanceFull {
		return api.InstanceFull{Instance: api.Instance{Name: name, Project: "default", Status: status}, State: state}
	}
	top, err := topCommand(incustest.Server{Instances: []api.InstanceFull{
		instance("web", "Running", &api.InstanceState{
			CPU: api.InstanceStateCPU{Usage: 2_500_000_000}, Memory: api.InstanceStateMemory{Usage: 64},
			Disk: map[string]api.InstanceStateDisk{"root": {Usage: 10}, "data": {Usage: 90}},
		}),
		instance("db", "Stopped", &api.InstanceState{}),
	}}).GetTop()

	require.NoError(t, err)
	require.Len(t, top.Instances, 1)
	assert.Equal(t, InstanceTop{Project: "default", Name: "web", CPUSeconds: 2.5, HasCPU: true, MemoryUsed: 64, DiskUsed: 10}, top.Instances[0])
}

func TestGetTopOnACluster(t *testing.T) {
	resources := &api.Resources{Memory: api.ResourcesMemory{Total: 1}}
	top, err := topCommand(incustest.Server{Resources: resources, MemberMetrics: map[string]string{
		"m1": `incus_procs_total{name="web",project="default"} 1`,
		"m2": `incus_procs_total{name="db",project="default"} 2`,
	}}).GetTop()

	require.NoError(t, err)
	assert.Nil(t, top.Resources, "the totals are one member's")
	require.Len(t, top.Instances, 2)
	assert.Equal(t, []string{"m1", "m2"}, []string{top.Instances[0].Location, top.Instances[1].Location})

	top, err = topCommand(incustest.Server{Resources: resources, Metrics: `incus_procs_total{name="web"} 1`}).GetTop()
	require.NoError(t, err)
	assert.Equal(t, resources, top.Resources)
}

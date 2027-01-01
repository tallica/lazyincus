package commands

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	incus "github.com/lxc/incus/v7/client"
	"github.com/lxc/incus/v7/shared/api"
)

// InstanceTop is one running instance's resource usage across all projects.
type InstanceTop struct {
	Project     string
	Name        string
	Type        string
	Location    string
	CPUSeconds  float64
	HasCPU      bool
	MemoryUsed  uint64
	MemoryTotal uint64
	DiskUsed    uint64
	DiskTotal   uint64
	Processes   int64
}

func (i InstanceTop) Key() string {
	return i.Location + "\x00" + i.Project + "\x00" + i.Name
}

// ServerTop is what the Top tab renders: host totals when available - not on a
// cluster, which answers with one member's - plus every active instance across
// all projects.
type ServerTop struct {
	Resources *api.Resources
	Instances []InstanceTop
}

var (
	openMetricLineRe  = regexp.MustCompile(`^(\w+)\{(.+)\}\s+([+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?)$`)
	openMetricLabelRe = regexp.MustCompile(`(\w+)="((?:[^"\\]|\\.)*)"`)
)

// GetTop reads per-instance CPU, memory, disk and process usage across all
// projects from /1.0/metrics (as `incus top --all-projects` does), falling
// back to the all-projects instance listing when metrics aren't available.
func (c *IncusCommand) GetTop() (*ServerTop, error) {
	client := c.unscopedClient()

	top := &ServerTop{}
	if !client.IsClustered() {
		if res, err := client.GetServerResources(); err == nil {
			top.Resources = res
		}
	}

	if instances, ok := readMetricsTop(client); ok {
		c.setConnected(true)
		top.Instances = instances
		return top, nil
	}

	fulls, err := client.GetInstancesFullAllProjects(api.InstanceTypeAny)
	c.NoteError(err)
	if err != nil {
		return nil, err
	}

	top.Instances = instancesTopFromFull(fulls)

	return top, nil
}

func readMetricsTop(client incus.InstanceServer) ([]InstanceTop, bool) {
	type targetMetrics struct {
		location string
		raw      string
	}

	var rawList []targetMetrics
	if client.IsClustered() {
		targets, err := client.GetClusterMemberNames()
		if err != nil || len(targets) == 0 {
			return nil, false
		}

		for _, target := range targets {
			raw, err := client.UseTarget(target).GetMetrics()
			if err != nil {
				return nil, false
			}
			rawList = append(rawList, targetMetrics{location: target, raw: raw})
		}
	} else {
		raw, err := client.GetMetrics()
		if err != nil || strings.TrimSpace(raw) == "" {
			return nil, false
		}
		rawList = []targetMetrics{{raw: raw}}
	}

	var all []InstanceTop
	for _, tm := range rawList {
		all = append(all, ParseTopMetrics(tm.raw, tm.location)...)
	}

	return all, true
}

// ParseTopMetrics extracts per-(project, name) resource counters from Incus's
// OpenMetrics endpoint, scoped by both project and instance name so identically
// named instances in two projects stay separate.
func ParseTopMetrics(raw, location string) []InstanceTop {
	type accum struct {
		item     InstanceTop
		memTotal float64
		memAvail float64
		fsSize   float64
		fsFree   float64
	}

	type key struct{ project, name string }
	var order []key
	byKey := map[key]*accum{}

	get := func(labels map[string]string) *accum {
		project := cmp.Or(labels["project"], api.ProjectDefaultName)
		name := labels["name"]
		if name == "" {
			return nil
		}

		k := key{project: project, name: name}
		acc, ok := byKey[k]
		if !ok {
			acc = &accum{item: InstanceTop{
				Project:  project,
				Name:     name,
				Type:     labels["type"],
				Location: location,
			}}
			byKey[k] = acc
			order = append(order, k)
		}
		if acc.item.Type == "" && labels["type"] != "" {
			acc.item.Type = labels["type"]
		}

		return acc
	}

	for line := range strings.Lines(raw) {
		line = strings.TrimSpace(line)
		m := openMetricLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		metric, labelPart, valStr := m[1], m[2], m[3]
		switch metric {
		case "incus_cpu_seconds_total",
			"incus_memory_MemTotal_bytes",
			"incus_memory_MemAvailable_bytes",
			"incus_filesystem_size_bytes",
			"incus_filesystem_free_bytes",
			"incus_procs_total":
		default:
			continue
		}

		val, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}

		labels := parseMetricLabels(labelPart)
		acc := get(labels)
		if acc == nil {
			continue
		}

		switch metric {
		case "incus_cpu_seconds_total":
			if labels["mode"] != "idle" {
				acc.item.CPUSeconds += val
				acc.item.HasCPU = true
			}
		case "incus_memory_MemTotal_bytes":
			acc.memTotal = val
		case "incus_memory_MemAvailable_bytes":
			acc.memAvail = val
		case "incus_filesystem_size_bytes":
			if labels["mountpoint"] == "/" {
				acc.fsSize = val
			}
		case "incus_filesystem_free_bytes":
			if labels["mountpoint"] == "/" {
				acc.fsFree = val
			}
		case "incus_procs_total":
			acc.item.Processes = int64(val)
		}
	}

	out := make([]InstanceTop, 0, len(order))
	for _, k := range order {
		acc := byKey[k]
		if acc.memTotal > 0 {
			acc.item.MemoryTotal = uint64(acc.memTotal)
			if used := acc.memTotal - acc.memAvail; used > 0 {
				acc.item.MemoryUsed = uint64(used)
			}
		}
		if acc.fsSize > 0 {
			acc.item.DiskTotal = uint64(acc.fsSize)
			if used := acc.fsSize - acc.fsFree; used > 0 {
				acc.item.DiskUsed = uint64(used)
			}
		}
		out = append(out, acc.item)
	}

	return out
}

func parseMetricLabels(raw string) map[string]string {
	matches := openMetricLabelRe.FindAllStringSubmatch(raw, -1)
	labels := make(map[string]string, len(matches))
	for _, m := range matches {
		labels[m[1]] = strings.ReplaceAll(m[2], `\"`, `"`)
	}

	return labels
}

func instancesTopFromFull(fulls []api.InstanceFull) []InstanceTop {
	out := make([]InstanceTop, 0, len(fulls))

	for i := range fulls {
		full := &fulls[i]
		active := strings.EqualFold(full.Status, "Running") || strings.EqualFold(full.Status, "Frozen")
		if full.State == nil && !active {
			continue
		}
		if !active && (full.State == nil || full.State.Pid <= 0) {
			continue
		}

		item := InstanceTop{
			Project:  cmp.Or(full.Project, api.ProjectDefaultName),
			Name:     full.Name,
			Type:     full.Type,
			Location: full.Location,
		}

		if state := full.State; state != nil {
			if state.CPU.Usage > 0 {
				item.CPUSeconds = time.Duration(state.CPU.Usage).Seconds()
				item.HasCPU = true
			}
			if state.Memory.Usage > 0 {
				item.MemoryUsed = uint64(state.Memory.Usage)
			}
			if state.Memory.Total > 0 {
				item.MemoryTotal = uint64(state.Memory.Total)
			}
			item.DiskUsed, item.DiskTotal = rootOrTotalDisk(state.Disk)
			if state.Processes > 0 {
				item.Processes = state.Processes
			}
		}

		out = append(out, item)
	}

	slices.SortFunc(out, func(a, b InstanceTop) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Name, b.Name))
	})

	return out
}

func rootOrTotalDisk(disks map[string]api.InstanceStateDisk) (used, total uint64) {
	if root, ok := disks["root"]; ok && root.Usage > 0 {
		var tot uint64
		if root.Total > 0 {
			tot = uint64(root.Total)
		}
		return uint64(root.Usage), tot
	}

	for _, d := range disks {
		if d.Usage > 0 {
			used += uint64(d.Usage)
		}
		if d.Total > 0 {
			total += uint64(d.Total)
		}
	}

	return used, total
}

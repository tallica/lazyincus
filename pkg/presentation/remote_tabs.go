package presentation

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/lxc/incus/v7/shared/api"
	"github.com/lxc/incus/v7/shared/units"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/i18n"
	"github.com/tallica/lazyincus/pkg/utils"
)

// ServerTop renders `incus top --all-projects`, with a host CPU/memory summary
// above when the server reports hardware resources, and live CPU% rates once a
// second sample has been taken.
func ServerTop(top *commands.ServerTop, rates map[string]float64, tr *i18n.TranslationSet) string {
	if top == nil {
		return ""
	}

	header := serverResourcesHeader(top.Resources)
	if len(top.Instances) == 0 {
		if header != "" {
			return header + "\n" + tr.NoRunningInstances
		}
		return tr.NoRunningInstances
	}

	items := slices.Clone(top.Instances)
	slices.SortStableFunc(items, func(a, b commands.InstanceTop) int {
		if len(rates) > 0 {
			if c := cmp.Compare(rates[b.Key()], rates[a.Key()]); c != 0 {
				return c
			}
		}
		return cmp.Or(
			cmp.Compare(b.CPUSeconds, a.CPUSeconds),
			cmp.Compare(b.MemoryUsed, a.MemoryUsed),
			cmp.Compare(b.DiskUsed, a.DiskUsed),
			cmp.Compare(a.Project, b.Project),
			cmp.Compare(a.Name, b.Name),
		)
	})

	showType := slices.ContainsFunc(items, func(i commands.InstanceTop) bool { return i.Type != "" })
	showLocation := slices.ContainsFunc(items, func(i commands.InstanceTop) bool { return i.Location != "" })

	cols := []string{"PROJECT", "NAME"}
	if showType {
		cols = append(cols, "TYPE")
	}
	if showLocation {
		cols = append(cols, "LOCATION")
	}
	cols = append(cols, "CPU", "MEMORY", "DISK", "PROCS")

	rows := make([][]string, 0, 1+len(items))
	rows = append(rows, cols)

	for _, item := range items {
		row := []string{
			utils.ColoredString(item.Project, color.FgCyan),
			item.Name,
		}
		if showType {
			row = append(row, displayTopType(item.Type))
		}
		if showLocation {
			row = append(row, utils.ColoredString(item.Location, color.FgCyan))
		}

		rate, hasRate := rates[item.Key()]
		row = append(row,
			formatTopCPU(item, rate, hasRate),
			formatTopBytes(item.MemoryUsed, color.FgGreen),
			formatTopBytes(item.DiskUsed, color.FgYellow),
			formatTopProcs(item.Processes),
		)
		rows = append(rows, row)
	}

	table, err := utils.RenderTable(rows)
	if err != nil {
		return err.Error()
	}

	if header != "" {
		return header + "\n" + table
	}

	return table
}

func serverResourcesHeader(res *api.Resources) string {
	if res == nil {
		return ""
	}

	var cpuParts []string
	if res.CPU.Total > 0 {
		threads := fmt.Sprintf("%d threads", res.CPU.Total)
		if res.CPU.Total == 1 {
			threads = "1 thread"
		}
		if res.CPU.Architecture != "" {
			threads += " (" + res.CPU.Architecture + ")"
		}
		cpuParts = append(cpuParts, threads)
	}
	if res.Load.Average1Min > 0 || res.Load.Average5Min > 0 || res.Load.Average10Min > 0 {
		cpuParts = append(cpuParts, fmt.Sprintf("load %.2f, %.2f, %.2f",
			res.Load.Average1Min, res.Load.Average5Min, res.Load.Average10Min))
	}

	output := ""
	if len(cpuParts) > 0 {
		output += utils.WithPadding("Host CPU: ", IdentityPadding) + strings.Join(cpuParts, " · ") + "\n"
	}
	if res.Memory.Total > 0 {
		pct := res.Memory.Used * 100 / res.Memory.Total
		colour := color.FgYellow
		if pct >= 90 {
			colour = color.FgRed
		}
		mem := fmt.Sprintf("%s / %s (%d%%)",
			units.GetByteSizeStringIEC(int64(res.Memory.Used), 2),
			units.GetByteSizeStringIEC(int64(res.Memory.Total), 2),
			pct)
		output += utils.WithPadding("Host memory: ", IdentityPadding) + utils.ColoredString(mem, colour) + "\n"
	}

	return output
}

func displayTopType(kind string) string {
	if kind == "virtual-machine" {
		return utils.ColoredString("vm", color.FgMagenta)
	}

	return kind
}

func formatTopCPU(item commands.InstanceTop, rate float64, hasRate bool) string {
	if !item.HasCPU && !hasRate {
		return utils.ColoredString("—", color.FgHiBlack)
	}

	cum := fmt.Sprintf("%.2fs", item.CPUSeconds)
	if !hasRate {
		return utils.ColoredString(cum, color.FgYellow)
	}

	colour := color.FgYellow
	if rate >= 80 {
		colour = color.FgRed
	}

	return utils.ColoredString(fmt.Sprintf("%5.1f%% (%s)", rate, cum), colour)
}

func formatTopBytes(used uint64, colour color.Attribute) string {
	if used == 0 {
		return utils.ColoredString("—", color.FgHiBlack)
	}

	return utils.ColoredString(units.GetByteSizeStringIEC(int64(used), 2), colour)
}

func formatTopProcs(procs int64) string {
	if procs <= 0 {
		return utils.ColoredString("—", color.FgHiBlack)
	}

	return strconv.FormatInt(procs, 10)
}

// FormatMonitorEvent renders one streaming event line for `incus monitor --all-projects`.
func FormatMonitorEvent(ev commands.MonitorEvent) string {
	const (
		timePad    = 10
		badgePad   = 15
		projectPad = 12
	)

	ts := utils.WithPadding(utils.ColoredString(ev.Timestamp.Local().Format(TimeFormat), color.FgYellow), timePad)
	badge := utils.WithPadding(monitorBadge(ev), badgePad)

	proj := cmp.Or(ev.Project, "-")
	projCell := utils.ColoredString(proj, color.FgCyan)
	if utils.DisplayWidth(projCell) >= projectPad {
		projCell += " "
	} else {
		projCell = utils.WithPadding(projCell, projectPad)
	}

	body := monitorBody(ev)
	if ev.Location != "" {
		body = strings.TrimSpace(body + "  " + utils.ColoredString("@"+ev.Location, color.FgHiBlack))
	}

	return strings.TrimRight(ts+badge+projCell+body, " ")
}

func monitorBadge(ev commands.MonitorEvent) string {
	switch ev.Type {
	case api.EventTypeLifecycle:
		switch {
		case hasAnySuffix(ev.Action, "-created", "-started", "-resumed"):
			return utils.ColoredString("◆ lifecycle", color.FgGreen)
		case hasAnySuffix(ev.Action, "-deleted", "-stopped", "-shutdown"):
			return utils.ColoredString("◆ lifecycle", color.FgRed)
		default:
			return utils.ColoredString("◆ lifecycle", color.FgCyan)
		}

	case api.EventTypeOperation:
		status := cmp.Or(ev.Status, "running")
		switch ev.StatusCode {
		case api.Success:
			return utils.ColoredString("✓ "+status, color.FgGreen)
		case api.Failure:
			return utils.ColoredString("✗ "+status, color.FgRed)
		case api.Cancelled:
			return utils.ColoredString("✗ "+status, color.FgMagenta)
		default:
			return utils.ColoredString("● "+status, color.FgYellow)
		}

	case api.EventTypeLogging, api.EventTypeNetworkACL:
		lvl := cmp.Or(ev.Level, "info")
		switch lvl {
		case "error", "eror", "crit", "panic", "fatal":
			return utils.ColoredString("✗ "+lvl, color.FgRed)
		case "warn", "warning":
			return utils.ColoredString("▲ "+lvl, color.FgYellow)
		case "debug":
			return utils.ColoredString("· "+lvl, color.FgHiBlack)
		default:
			return utils.ColoredString("· "+lvl, color.FgGreen)
		}

	default:
		return utils.ColoredString("· "+cmp.Or(ev.Type, "event"), color.FgCyan)
	}
}

func monitorBody(ev commands.MonitorEvent) string {
	var parts []string
	add := func(s string) {
		if s != "" {
			parts = append(parts, s)
		}
	}

	switch ev.Type {
	case api.EventTypeLifecycle:
		add(ev.Action)
		if ev.Source != "" {
			add(utils.ColoredString(ev.Source, color.FgCyan))
		}
		if ev.Requestor != "" {
			add(utils.ColoredString(ev.Requestor, color.FgHiBlack))
		}

	case api.EventTypeOperation:
		add(cmp.Or(ev.Description, ev.Class))
		if ev.Target != "" {
			add(utils.ColoredString(ev.Target, color.FgCyan))
		}
		add(ev.Progress)
		if ev.Err != "" {
			add(utils.ColoredString(ev.Err, color.FgRed))
		}

	default:
		add(ev.Message)
		if ev.Context != "" {
			add(utils.ColoredString(ev.Context, color.FgHiBlack))
		}
	}

	return strings.Join(parts, "  ")
}

func hasAnySuffix(s string, suffixes ...string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(s, suffix) {
			return true
		}
	}

	return false
}

// StoragePools renders `incus storage list`, enriched with each pool's space usage.
func StoragePools(pools []*commands.StoragePool, tr *i18n.TranslationSet) string {
	if len(pools) == 0 {
		return tr.NoStoragePools
	}

	showState := slices.ContainsFunc(pools, func(p *commands.StoragePool) bool { return p.Pool.Status != "" })
	showSpace := slices.ContainsFunc(pools, func(p *commands.StoragePool) bool { return p.Space != nil && p.Space.Total > 0 })
	showSource := slices.ContainsFunc(pools, func(p *commands.StoragePool) bool { return p.Pool.Config["source"] != "" })
	showDesc := slices.ContainsFunc(pools, func(p *commands.StoragePool) bool { return p.Pool.Description != "" })

	header := []string{"NAME", "DRIVER"}
	if showState {
		header = append(header, "STATE")
	}
	if showSpace {
		header = append(header, "SPACE")
	}
	header = append(header, "USED BY")
	if showSource {
		header = append(header, "SOURCE")
	}
	if showDesc {
		header = append(header, "DESCRIPTION")
	}

	rows := make([][]string, 0, 1+len(pools))
	rows = append(rows, header)

	for _, p := range pools {
		row := []string{
			p.Pool.Name,
			utils.ColoredString(p.Pool.Driver, color.FgMagenta),
		}
		if showState {
			row = append(row, formatPoolState(p.Pool.Status))
		}
		if showSpace {
			row = append(row, formatPoolSpace(p.Space))
		}
		row = append(row, formatPoolUsedBy(len(p.Pool.UsedBy)))
		if showSource {
			row = append(row, utils.ColoredString(p.Pool.Config["source"], color.FgCyan))
		}
		if showDesc {
			row = append(row, p.Pool.Description)
		}
		rows = append(rows, row)
	}

	table, err := utils.RenderTable(rows)
	if err != nil {
		return err.Error()
	}

	return table
}

func formatPoolState(status string) string {
	lower := strings.ToLower(status)
	switch lower {
	case "created":
		return utils.ColoredString(lower, color.FgGreen)
	case "pending":
		return utils.ColoredString(lower, color.FgYellow)
	case "errored":
		return utils.ColoredString(lower, color.FgRed)
	default:
		return lower
	}
}

func formatPoolSpace(space *api.ResourcesStoragePoolSpace) string {
	if space == nil || space.Total == 0 {
		return utils.ColoredString("—", color.FgHiBlack)
	}

	pct := space.Used * 100 / space.Total
	colour := color.FgYellow
	if pct >= 90 {
		colour = color.FgRed
	}

	return utils.ColoredString(fmt.Sprintf("%s / %s (%d%%)",
		units.GetByteSizeStringIEC(int64(space.Used), 2),
		units.GetByteSizeStringIEC(int64(space.Total), 2),
		pct), colour)
}

func formatPoolUsedBy(count int) string {
	s := strconv.Itoa(count)
	if count == 0 {
		return utils.ColoredString(s, color.FgHiBlack)
	}

	return utils.ColoredString(s, color.FgGreen)
}

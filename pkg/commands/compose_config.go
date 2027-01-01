package commands

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"github.com/blang/semver/v4"
	"github.com/goccy/go-yaml"
)

// composeDirEnv is incus-compose's own variable for --project-directory.
const composeDirEnv = "INCUS_COMPOSE_PROJECT_DIRECTORY"

// ComposeCmd is an incus-compose command against the stack in dir, on c's
// remote. The directory goes in the environment as well as being the
// working directory: `-P` sets composeDirEnv for the whole process, which
// would otherwise point every stack at the one it names.
func (c *IncusCommand) ComposeCmd(dir string, args ...string) *exec.Cmd {
	cmd := c.OSCommand.NewCmd("incus-compose", args...)
	cmd.Dir = dir
	// exec.Cmd keeps the last of a duplicated variable.
	cmd.Env = append(cmd.Env, composeDirEnv+"="+dir)

	return WithRemote(cmd, c.RemoteName())
}

// WithRemote points an `incus` or incus-compose command at remote, which
// both read from INCUS_REMOTE.
func WithRemote(cmd *exec.Cmd, remote string) *exec.Cmd {
	if remote != "" {
		cmd.Env = append(cmd.Env, "INCUS_REMOTE="+remote)
	}

	return cmd
}

// composeBuildsFirst is 1.6 with its pre-releases: -0 sorts before any of them.
var composeBuildsFirst = semver.MustParse("1.6.0-0")

// ComposeBuildsBeforeRecreating is whether `up --build` builds first and recreates only
// what changed: before 1.6 it deletes every built service, then builds.
func (c *IncusCommand) ComposeBuildsBeforeRecreating() bool {
	// Not --short or --format: 1.6 added both.
	output, err := composeStdout(c.OSCommand.NewCmd("incus-compose", "version"))
	if err != nil {
		c.Log.Debug().Err(err).Msg("no incus-compose version")
		return false
	}

	version, err := parseComposeVersion(string(output))
	if err != nil {
		c.Log.Debug().Err(err).Msg("unreadable incus-compose version")
		return false
	}

	return version.GTE(composeBuildsFirst)
}

// parseComposeVersion reads `incus-compose version v1.6.0`.
func parseComposeVersion(output string) (semver.Version, error) {
	version := strings.TrimPrefix(strings.TrimSpace(output), "incus-compose version ")

	return semver.Parse(strings.TrimPrefix(version, "v"))
}

// composeConfig runs `incus-compose config --format json` for the stack in
// dir: a real, if fast, subprocess, though one that never asks the daemon.
func (c *IncusCommand) composeConfig(dir string) (string, error) {
	output, err := composeStdout(c.ComposeCmd(dir, "config", "--format", "json"))

	return string(output), err
}

// LoadComposeStack reads the stack in dir: the project name incus-compose
// would act on and the services its file declares. A directory with no
// compose file still comes back, Err saying why.
func (c *IncusCommand) LoadComposeStack(dir string) *ComposeStack {
	stack := &ComposeStack{Dir: dir}

	// Said without a subprocess, and in fewer words than incus-compose's.
	if stack.Err = CheckStackDir(dir); stack.Err != nil {
		return stack
	}

	output, err := c.composeConfig(dir)
	if err == nil {
		stack.Name, stack.Services, err = parseComposeConfig(output)
	}

	stack.Err = err

	if err == nil {
		c.setComposeHashes(stack)
	}

	return stack
}

// setComposeHashes leaves the hashes empty if `config --hash` fails.
func (c *IncusCommand) setComposeHashes(stack *ComposeStack) {
	// An argument, not a shell word: nothing expands the `*`.
	output, err := composeStdout(c.ComposeCmd(stack.Dir, "config", "--hash", "*"))
	if err != nil {
		c.Log.Debug().Err(err).Str("dir", stack.Dir).Msg("no compose config hashes")
		return
	}

	hashes := parseComposeHashes(string(output))
	for i := range stack.Services {
		stack.Services[i].Hash = hashes[stack.Services[i].Name]
	}
}

// parseComposeHashes reads `config --hash`'s `<service> <hash>` lines.
func parseComposeHashes(output string) map[string]string {
	hashes := map[string]string{}

	for line := range strings.Lines(output) {
		fields := strings.Fields(line)
		if len(fields) == 2 {
			hashes[fields[0]] = fields[1]
		}
	}

	return hashes
}

// ComposeStackConfig is the whole of `incus-compose config` for the stack
// in dir, in YAML - through JSON, for the reason ComposeServiceConfig gives.
func (c *IncusCommand) ComposeStackConfig(dir string) (string, error) {
	output, err := c.composeConfig(dir)
	if err != nil {
		return "", err
	}

	data, err := yaml.JSONToYAML([]byte(output))
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// ComposeServiceConfig is one service's definition from the compose file in
// dir, as incus-compose normalized it, in YAML. found is false for a service
// the file no longer declares.
func (c *IncusCommand) ComposeServiceConfig(dir, service string) (definition string, found bool, err error) {
	output, err := c.composeConfig(dir)
	if err != nil {
		return "", false, err
	}

	// The service's JSON is handed to YAML untouched: decoding it through
	// map[string]any first turns every count in the compose file into a
	// float64, and `replicas: 2` renders as 2.0.
	var config struct {
		Services map[string]json.RawMessage `json:"services"`
	}

	if err := json.Unmarshal([]byte(output), &config); err != nil {
		return "", false, err
	}

	raw, ok := config.Services[service]
	if !ok {
		return "", false, nil
	}

	data, err := yaml.JSONToYAML(raw)
	if err != nil {
		return "", false, err
	}

	return string(data), true, nil
}

// composeConfigOutput is the slice of `incus-compose config --format json`
// lazyincus reads: the project name it would act on, and the services it
// declares.
type composeConfigOutput struct {
	Name     string                       `json:"name"`
	Services map[string]composeServiceDef `json:"services"`
}

// composeServiceDef is one service as `incus-compose config` prints it.
// Compose normalizes every short form to these long ones, so a port is
// always an object and depends_on always a map, whatever the file said.
type composeServiceDef struct {
	Image string `json:"image"`
	// Command is a list once normalized, but a file compose can't normalize
	// leaves a string through; RawMessage so neither shape fails the parse
	// and empties the panel.
	Command json.RawMessage `json:"command"`
	Restart string          `json:"restart"`
	Deploy  struct {
		Replicas *int `json:"replicas"`
	} `json:"deploy"`
	Ports []struct {
		Target    int    `json:"target"`
		Published string `json:"published"`
		Protocol  string `json:"protocol"`
	} `json:"ports"`
	Volumes []struct {
		Source   string `json:"source"`
		Target   string `json:"target"`
		ReadOnly bool   `json:"read_only"`
	} `json:"volumes"`
	Devices []struct {
		Source string `json:"source"`
		Target string `json:"target"`
	} `json:"devices"`
	DependsOn map[string]struct{} `json:"depends_on"`
}

// commandStr is the command as a shell line, from either shape.
func (def composeServiceDef) commandStr() string {
	if len(def.Command) == 0 {
		return ""
	}

	var list []string
	if err := json.Unmarshal(def.Command, &list); err == nil {
		return strings.Join(list, " ")
	}

	var line string
	if err := json.Unmarshal(def.Command, &line); err == nil {
		return line
	}

	return ""
}

// portsStr renders published:target, the way `docker compose ps` prints a
// mapping, with the protocol only when it isn't the tcp default.
func (def composeServiceDef) portsStr() []string {
	ports := make([]string, 0, len(def.Ports))

	for _, port := range def.Ports {
		mapping := fmt.Sprintf("%s:%d", port.Published, port.Target)
		if port.Protocol != "" && port.Protocol != "tcp" {
			mapping += "/" + port.Protocol
		}

		ports = append(ports, mapping)
	}

	return ports
}

// volumesStr renders source:target - a volume name or a host path on the
// left, whichever the compose file used.
func (def composeServiceDef) volumesStr() []string {
	volumes := make([]string, 0, len(def.Volumes))

	for _, volume := range def.Volumes {
		mount := volume.Source + ":" + volume.Target
		if volume.ReadOnly {
			mount += " (ro)"
		}

		volumes = append(volumes, mount)
	}

	return volumes
}

func (def composeServiceDef) devicesStr() []string {
	devices := make([]string, 0, len(def.Devices))

	for _, device := range def.Devices {
		devices = append(devices, device.Source+":"+device.Target)
	}

	return devices
}

// dependsOnStr is sorted: the map the JSON decodes to has no order of its
// own, and a list that reshuffles between refreshes reads as a change.
func (def composeServiceDef) dependsOnStr() []string {
	names := make([]string, 0, len(def.DependsOn))

	for name := range def.DependsOn {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

// parseComposeConfig extracts the project name and the declared services
// from `incus-compose config --format json` output. The name is the one
// incus-compose itself would act on (the directory, unless
// -p/INCUS_COMPOSE_PROJECT_NAME or the file overrides it).
func parseComposeConfig(output string) (string, []ComposeService, error) {
	var cfg composeConfigOutput
	if err := json.Unmarshal([]byte(output), &cfg); err != nil {
		return "", nil, err
	}

	services := make([]ComposeService, 0, len(cfg.Services))

	for name, definition := range cfg.Services {
		replicas := 1
		if definition.Deploy.Replicas != nil {
			replicas = *definition.Deploy.Replicas
		}

		services = append(services, ComposeService{
			Name:      name,
			Image:     definition.Image,
			Replicas:  replicas,
			Command:   definition.commandStr(),
			Restart:   definition.Restart,
			Ports:     definition.portsStr(),
			Volumes:   definition.volumesStr(),
			Devices:   definition.devicesStr(),
			DependsOn: definition.dependsOnStr(),
		})
	}

	return cfg.Name, services, nil
}

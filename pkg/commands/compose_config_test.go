package commands

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseComposeConfig(t *testing.T) {
	name, services, err := parseComposeConfig(`{
		"name": "playground",
		"services": {
			"web": {"image": "images:alpine/3.20"},
			"db": {"image": "postgres:16", "deploy": {"replicas": 2}}
		}
	}`)

	assert.NoError(t, err)
	assert.Equal(t, "playground", name)

	byName := map[string]ComposeService{}
	for _, service := range services {
		byName[service.Name] = service
	}

	assert.Equal(t, "images:alpine/3.20", byName["web"].Image)
	// Replicas defaults to one, the way compose reads a service with no
	// deploy block.
	assert.Equal(t, 1, byName["web"].Replicas)
	assert.Equal(t, 2, byName["db"].Replicas)
}

// The long forms compose normalizes every short one to, as
// `incus-compose config --format json` prints them.
func TestParseComposeConfigServiceDefinition(t *testing.T) {
	_, services, err := parseComposeConfig(`{
		"name": "zigbee2mqtt",
		"services": {
			"zigbee2mqtt": {
				"image": "koenkk/zigbee2mqtt:2.14",
				"command": ["mosquitto", "-c", "/mosquitto-no-auth.conf"],
				"restart": "unless-stopped",
				"depends_on": {"mosquitto": {"condition": "service_started"}},
				"ports": [
					{"target": 8080, "published": "8191", "protocol": "tcp"},
					{"target": 5353, "published": "5353", "protocol": "udp"}
				],
				"volumes": [
					{"type": "volume", "source": "zigbee2mqtt_data", "target": "/app/data"},
					{"type": "bind", "source": "/run/udev", "target": "/run/udev", "read_only": true}
				],
				"devices": [{"source": "/dev/ttyUSB0", "target": "/dev/ttyUSB0"}]
			}
		}
	}`)

	assert.NoError(t, err)
	assert.Len(t, services, 1)

	service := services[0]
	assert.Equal(t, "mosquitto -c /mosquitto-no-auth.conf", service.Command)
	assert.Equal(t, "unless-stopped", service.Restart)
	assert.Equal(t, []string{"8191:8080", "5353:5353/udp"}, service.Ports)
	assert.Equal(t, []string{"zigbee2mqtt_data:/app/data", "/run/udev:/run/udev (ro)"}, service.Volumes)
	assert.Equal(t, []string{"/dev/ttyUSB0:/dev/ttyUSB0"}, service.Devices)
	assert.Equal(t, []string{"mosquitto"}, service.DependsOn)
}

// A compose file compose couldn't normalize leaves a string command
// through, which mustn't fail the parse and empty the panel.
func TestParseComposeConfigStringCommand(t *testing.T) {
	_, services, err := parseComposeConfig(`{
		"name": "playground",
		"services": {"web": {"command": "nginx -g daemon off;"}}
	}`)

	assert.NoError(t, err)
	assert.Len(t, services, 1)
	assert.Equal(t, "nginx -g daemon off;", services[0].Command)
}

func TestParseComposeConfigNoServices(t *testing.T) {
	name, services, err := parseComposeConfig(`{"name": "playground"}`)

	assert.NoError(t, err)
	assert.Equal(t, "playground", name)
	assert.Empty(t, services)
}

func TestParseComposeConfigInvalidJSON(t *testing.T) {
	_, _, err := parseComposeConfig("not json")
	assert.Error(t, err)
}

func TestComposeVersionsThatBuildFirst(t *testing.T) {
	for version, want := range map[string]bool{
		"v1.4.1": false, "v1.5.3": false, "v1.5.4-0.20261231113311-750c13cfed6e": false,
		"v1.6.0-beta.1": true, "v1.6.0-dev.0": true, "v1.6.0": true, "v1.10.0": true, "v2.0.0-beta.1": true,
	} {
		parsed, err := parseComposeVersion("incus-compose version " + version + "\n")
		assert.NoError(t, err, version)
		assert.Equal(t, want, parsed.GTE(composeBuildsFirst), version)
	}

	for _, output := range []string{"", "incus-compose version dev\n", "incus-compose version v1.6\n"} {
		_, err := parseComposeVersion(output)
		assert.Error(t, err, output)
	}
}

// `config --hash` prints a `<service> <hash>` line each; anything else is
// skipped rather than taken for a hash.
func TestParseComposeHashes(t *testing.T) {
	assert.Equal(t,
		map[string]string{"db": "v1:bbb", "web": "v1:aaa"},
		parseComposeHashes("db v1:bbb\n\nweb v1:aaa\nwarning: something odd\n"))
	assert.Empty(t, parseComposeHashes(""))
}

func TestLoadComposeStackIgnoresWarnings(t *testing.T) {
	c := NewDummyIncusCommand()
	c.OSCommand.command = func(_ string, args ...string) *exec.Cmd {
		output := `{"name": "caddy", "services": {"web": {}}}`
		if args[1] == "--hash" {
			output = "web v1:a"
		}

		return exec.Command("sh", "-c", `echo "20:13:35 WRN a warning" >&2; echo "$1"`, "sh", output)
	}

	stack := c.LoadComposeStack(t.TempDir())

	assert.NoError(t, stack.Err)
	assert.Equal(t, "caddy", stack.Name)
	assert.Len(t, stack.Services, 1)
	assert.Equal(t, "v1:a", stack.Services[0].Hash)

	_, err := c.ComposeStackConfig(t.TempDir())
	assert.NoError(t, err)
}

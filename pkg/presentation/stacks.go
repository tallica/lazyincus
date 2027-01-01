package presentation

import (
	"github.com/fatih/color"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/config"
	"github.com/tallica/lazyincus/pkg/utils"
)

// stackErrorStyles spells a stack whose compose config couldn't be read.
var stackErrorStyles = map[string]string{"short": "!", "icon": "✗"}

// stackUnreachableStyles spells a stack whose remote didn't answer.
var stackUnreachableStyles = map[string]string{"short": "?", "icon": "?"}

// GetStackDisplayStrings is a Stacks row: name, status and directory, home
// written as `~`.
func GetStackDisplayStrings(
	guiConfig *config.GuiConfig, stack *commands.ComposeStack, home string,
	updates map[string]commands.UpstreamStatus,
) []string {
	return []string{
		stack.Title(),
		withStackMarkers(displayStackStatus(guiConfig, stack), stack, updates),
		commands.ShortenHome(stack.Dir, home),
	}
}

// withStackMarkers adds ↑ for a newer build or tag, else ! for beacon's error.
func withStackMarkers(status string, stack *commands.ComposeStack, updates map[string]commands.UpstreamStatus) string {
	switch {
	case imageNewer(updates, stack.Images...) || stack.Beacon.Status == commands.BeaconUpdateAvailable:
		return status + " " + newerMarker()
	case stack.Beacon.Status == commands.BeaconError:
		return status + " " + utils.ColoredString("!", color.FgRed)
	}

	return status
}

// StackPath is the stack's directory with home written as `~`.
func StackPath(stack *commands.ComposeStack, home string) string {
	return commands.ShortenHome(stack.Dir, home)
}

func displayStackStatus(guiConfig *config.GuiConfig, stack *commands.ComposeStack) string {
	switch {
	case stack.Err != nil:
		return styledStackState(guiConfig, "error", stackErrorStyles, color.FgRed)
	case stack.StatusErr != nil:
		return styledStackState(guiConfig, "unreachable", stackUnreachableStyles, color.FgRed)
	case len(stack.Changed()) > 0:
		return DisplayRolledUpStatus(guiConfig, stack.Status()) + " " + displayChanged(guiConfig, true)
	default:
		return DisplayRolledUpStatus(guiConfig, stack.Status())
	}
}

func styledStackState(guiConfig *config.GuiConfig, display string, styles map[string]string, colour color.Attribute) string {
	if styled, ok := styles[guiConfig.InstanceStatusStyle]; ok {
		display = styled
	}

	return utils.ColoredString(display, colour)
}

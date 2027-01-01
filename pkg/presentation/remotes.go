package presentation

import (
	"github.com/fatih/color"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/i18n"
	"github.com/tallica/lazyincus/pkg/utils"
)

const (
	RemoteNameColumn   = 0
	MinRemoteNameWidth = 10
	MinRemoteAddrWidth = 12
)

// RemoteStatus is what the session knows about a remote on its Info tab.
type RemoteStatus struct {
	// Failure is why the session couldn't move onto it, empty if it didn't fail.
	Failure     string
	Active      bool
	Connected   bool
	Connecting  bool
	Version     string
	SupportsOCI bool
	Project     string
	ReadOnly    bool
}

// GetRemoteDisplayStrings is a Remotes row: the active remote marked *,
// read-only when any remote in the list is, and its URL when any has one.
func GetRemoteDisplayStrings(
	remote *commands.Remote, active, readOnly, showReadOnly, showAddr bool, tr *i18n.TranslationSet,
) []string {
	name := "  " + remote.Name
	if active {
		name = utils.ColoredString("* "+remote.Name, color.FgGreen)
	}

	cells := []string{name}

	if showReadOnly {
		ro := ""
		if readOnly {
			ro = utils.ColoredString(tr.ReadOnly, color.FgYellow)
		}

		cells = append(cells, ro)
	}

	if showAddr {
		cells = append(cells, remote.Addr)
	}

	return cells
}

// RemoteInfo is a remote's Info tab.
func RemoteInfo(remote *commands.Remote, status RemoteStatus, tr *i18n.TranslationSet) string {
	if remote == nil {
		return ""
	}

	line := func(label, value string) string {
		if value == "" {
			return ""
		}

		return utils.WithPadding(label+": ", IdentityPadding) + value + "\n"
	}

	output := line("Name", remote.Name)
	output += line("URL", remote.Addr)
	output += line("Auth", remote.AuthType)
	if remote.Default {
		output += line("Default", tr.Yes)
	}
	if status.ReadOnly {
		output += line("Access", utils.ColoredString(tr.ReadOnly, color.FgYellow))
	}

	switch {
	case status.Connecting:
		output += line("Status", utils.ColoredString(tr.ConnectingStatus, color.FgYellow))
	case status.Failure != "":
		output += line("Status", utils.ColoredString(status.Failure, color.FgRed))
	case status.Active && status.Connected:
		output += line("Status", utils.ColoredString("connected", color.FgGreen))
	case status.Active:
		output += line("Status", utils.ColoredString("unreachable", color.FgRed))
	}

	if status.Active {
		output += line("Version", status.Version)
		output += line("Project", status.Project)
		if status.Connected {
			oci := tr.Yes
			if !status.SupportsOCI {
				oci = tr.No
			}
			output += line("OCI images", oci)
		}
	}

	return output
}

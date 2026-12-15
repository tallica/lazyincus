// Package config handles all the user-configuration. The fields here are
// all in PascalCase but in your actual config.yml they'll be in camelCase.
// You can open your config file with 'o', or edit it in $VISUAL/$EDITOR
// with 'O'. Changes are picked up without a restart, aside from the few
// options noted in docs/Config.md as startup-only.
package config

import (
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
)

// UserConfig holds all of the user-configurable options
type UserConfig struct {
	// Gui is for configuring visual things like colors and whether we show or
	// hide things
	Gui GuiConfig `yaml:"gui,omitempty"`

	// ConfirmOnQuit when enabled prompts you to confirm you want to quit when you
	// hit esc or q when no confirmation panels are open
	ConfirmOnQuit bool `yaml:"confirmOnQuit,omitempty"`

	// OS determines what defaults are set for opening files and links
	OS OSConfig `yaml:"oS,omitempty"`

	// Remotes holds settings for individual Incus remotes, by the name the
	// incus CLI knows them by.
	Remotes map[string]RemoteConfig `yaml:"remotes,omitempty"`

	// For demo purposes: any list item with one of these strings as a substring
	// will be filtered out and not displayed.
	Ignore []string `yaml:"ignore,omitempty"`
}

// RemoteConfig is the settings for one Incus remote.
type RemoteConfig struct {
	// ReadOnly refuses every key that would change something on the remote.
	ReadOnly bool `yaml:"readOnly,omitempty"`

	// Color marks the remote's name in the footer and the panels acting on it.
	Color string `yaml:"color,omitempty"`
}

// ThemeConfig is for setting the colors of panels and some text.
type ThemeConfig struct {
	ActiveBorderColor   []string `yaml:"activeBorderColor,omitempty"`
	InactiveBorderColor []string `yaml:"inactiveBorderColor,omitempty"`
	SelectedLineBgColor []string `yaml:"selectedLineBgColor,omitempty"`
	// InactiveSelectedLineBgColor is the selected row of the list the main
	// panel is showing while something else has the focus.
	InactiveSelectedLineBgColor []string `yaml:"inactiveSelectedLineBgColor,omitempty"`
	OptionsTextColor            []string `yaml:"optionsTextColor,omitempty"`
}

// DarkTheme and LightTheme: see docs/Config.md, "gui".
var (
	DarkTheme = ThemeConfig{
		ActiveBorderColor:           []string{"green", "bold"},
		InactiveBorderColor:         []string{"default"},
		SelectedLineBgColor:         []string{"#515151", "bold"},
		InactiveSelectedLineBgColor: []string{"#3b3b3b", "bold"},
		OptionsTextColor:            []string{"blue"},
	}
	LightTheme = ThemeConfig{
		ActiveBorderColor:           []string{"green"},
		InactiveBorderColor:         []string{"default"},
		SelectedLineBgColor:         []string{"#e4e4e4"},
		InactiveSelectedLineBgColor: []string{"#eeeeee"},
		OptionsTextColor:            []string{"blue"},
	}
)

// Over is t with defaults' value for each key t leaves unset.
func (t ThemeConfig) Over(defaults ThemeConfig) ThemeConfig {
	or := func(set, fallback []string) []string {
		if len(set) == 0 {
			return fallback
		}

		return set
	}

	return ThemeConfig{
		ActiveBorderColor:           or(t.ActiveBorderColor, defaults.ActiveBorderColor),
		InactiveBorderColor:         or(t.InactiveBorderColor, defaults.InactiveBorderColor),
		SelectedLineBgColor:         or(t.SelectedLineBgColor, defaults.SelectedLineBgColor),
		InactiveSelectedLineBgColor: or(t.InactiveSelectedLineBgColor, defaults.InactiveSelectedLineBgColor),
		OptionsTextColor:            or(t.OptionsTextColor, defaults.OptionsTextColor),
	}
}

// GuiConfig is for configuring visual things like colors and whether we show or
// hide things
type GuiConfig struct {
	// ScrollHeight determines how many characters you scroll at a time when
	// scrolling the main panel
	ScrollHeight int `yaml:"scrollHeight,omitempty"`

	// Language determines which language the GUI is displayed in. English is
	// currently the only supported language.
	Language string `yaml:"language,omitempty"`

	// ScrollPastBottom determines whether you can scroll past the bottom of the
	// main view
	ScrollPastBottom bool `yaml:"scrollPastBottom,omitempty"`

	// IgnoreMouseEvents is for when you do not want to use your mouse to interact
	// with anything
	IgnoreMouseEvents bool `yaml:"mouseEvents,omitempty"`

	// Theme determines what colors and color attributes your panel borders have.
	Theme ThemeConfig `yaml:"theme,omitempty"`

	// ReturnImmediately determines whether you get the 'press enter to return to
	// lazyincus' message after a subprocess has completed.
	ReturnImmediately bool `yaml:"returnImmediately,omitempty"`

	// CommandOutput is where compose and backup verbs run: "dock", a pane
	// under the main panel, or "terminal", handed the whole screen.
	CommandOutput string `yaml:"commandOutput,omitempty"`

	// WrapMainPanel determines whether we use word wrap on the main panel
	WrapMainPanel bool `yaml:"wrapMainPanel,omitempty"`

	// If 0.333, then the side panel will be 1/3 of the screen's width
	SidePanelWidth float64 `yaml:"sidePanelWidth"`

	// ExpandFocusedSidePanel gives the focused side panel the space the
	// others aren't using, collapsing them to their title. Useful once
	// there are enough panels that an even split leaves each one short.
	ExpandFocusedSidePanel bool `yaml:"expandFocusedSidePanel,omitempty"`

	// ShowAllSnapshots starts the Snapshots panel listing every instance's
	// snapshots rather than following the selected instance.
	ShowAllSnapshots bool `yaml:"showAllSnapshots,omitempty"`

	// CollapseStacksElsewhere collapses Stacks and Services to their titles
	// on a remote with no stack listed, and starts the focus on Instances.
	CollapseStacksElsewhere bool `yaml:"collapseStacksElsewhere"`

	// Determines whether we show the bottom line (the one containing keybinding
	// info and the status of the app).
	ShowBottomLine bool `yaml:"showBottomLine"`

	// ScreenMode allow user to specify which screen mode will be used on startup
	ScreenMode string `yaml:"screenMode,omitempty"`

	// Determines the style of the instance status display in the instances
	// panel. "long": full words (default), "short": one or two characters,
	// "icon": unicode emoji.
	InstanceStatusStyle string `yaml:"instanceStatusStyle"`

	// Window border style.
	// One of 'rounded' (default) | 'single' | 'double' | 'hidden'
	Border string `yaml:"border"`

	// InstanceColumns controls which columns the Instances panel shows, and
	// in what order. Valid values: "name", "status", "type", "ipv4", "ipv6",
	// "project", "service", "health", "image", "snapshots", "update". Unknown
	// values are ignored; omitted values are simply not shown. "project" is
	// added automatically whenever the list spans more than one project.
	InstanceColumns []string `yaml:"instanceColumns,omitempty"`

	// ServiceColumns controls which columns the Services panel shows, and in
	// what order. Valid values: "name", "status", "update", "replicas",
	// "type", "ipv4", "ipv6", "health", "image", "snapshots". Everything but
	// "replicas" rolls the service's instances up the way the Instances panel
	// renders one, "update" adding what only a service knows.
	ServiceColumns []string `yaml:"serviceColumns,omitempty"`

	// CheckImageUpdatesOnStart checks the OCI images instances were created
	// from against their registries at startup, as `g` on the Images tab
	// does.
	CheckImageUpdatesOnStart bool `yaml:"checkImageUpdatesOnStart,omitempty"`
}

// DefaultInstanceColumns is the Instances panel's column set/order when the
// user hasn't customized InstanceColumns.
var DefaultInstanceColumns = []string{"name", "status", "update", "health", "type", "ipv4", "snapshots"}

// DefaultServiceColumns is the Services panel's column set/order when the
// user hasn't customized ServiceColumns.
var DefaultServiceColumns = []string{"name", "status", "update", "replicas", "health", "ipv4", "snapshots"}

// OSConfig contains config on the level of the os
type OSConfig struct {
	// OpenCommand is the command for opening a file
	OpenCommand string `yaml:"openCommand,omitempty"`

	// OpenLinkCommand is the command for opening a link
	OpenLinkCommand string `yaml:"openLinkCommand,omitempty"`

	// CopyToClipboardCommand is the command that text to be copied is piped
	// into (on its stdin). When left empty, lazyincus uses the first of
	// pbcopy, wl-copy, xclip or xsel that it finds on your PATH.
	CopyToClipboardCommand string `yaml:"copyToClipboardCommand,omitempty"`
}

// GetDefaultConfig returns the application default configuration, which the
// user's config.yml is read on top of.
func GetDefaultConfig() UserConfig {
	return UserConfig{
		Gui: GuiConfig{
			ScrollHeight:            2,
			Language:                "en",
			ScrollPastBottom:        false,
			IgnoreMouseEvents:       false,
			ReturnImmediately:       false,
			CommandOutput:           "terminal",
			ExpandFocusedSidePanel:  false,
			ShowAllSnapshots:        false,
			CollapseStacksElsewhere: true,
			WrapMainPanel:           true,
			SidePanelWidth:          0.3333,
			ShowBottomLine:          true,
			ScreenMode:              "normal",
			InstanceStatusStyle:     "long",
			InstanceColumns:         DefaultInstanceColumns,
			ServiceColumns:          DefaultServiceColumns,
		},
		ConfirmOnQuit: false,
		OS:            GetPlatformDefaultConfig(),
	}
}

// AppConfig contains the base configuration fields required for lazyincus.
type AppConfig struct {
	Debug       bool
	Version     string
	Commit      string
	BuildDate   string
	Name        string
	BuildSource string
	UserConfig  *UserConfig
	ConfigDir   string
	// ReadOnly is --read-only: every remote read-only, whatever the config.
	ReadOnly bool
	// LogFormat is --log-format: how development.log is written.
	LogFormat string
}

// NewAppConfig makes a new app config
func NewAppConfig(name, version, commit, date string, buildSource string, debuggingFlag bool) (*AppConfig, error) {
	configDir, err := findOrCreateConfigDir(name)
	if err != nil {
		return nil, err
	}

	userConfig, err := loadUserConfigWithDefaults(configDir)
	if err != nil {
		return nil, err
	}

	appConfig := &AppConfig{
		Name:        name,
		Version:     version,
		Commit:      commit,
		BuildDate:   date,
		Debug:       debuggingFlag || os.Getenv("DEBUG") == "TRUE",
		BuildSource: buildSource,
		UserConfig:  userConfig,
		ConfigDir:   configDir,
	}

	return appConfig, nil
}

// configDir is the lookup order docs/Config.md#locations gives.
func configDir(projectName string) string {
	if dir := os.Getenv("CONFIG_DIR"); dir != "" {
		return dir
	}

	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, projectName)
	}

	xdgDefault := filepath.Join(os.Getenv("HOME"), ".config", projectName)
	if _, err := os.Stat(xdgDefault); err == nil {
		return xdgDefault
	}

	base, err := os.UserConfigDir()
	if err != nil {
		base = filepath.Join(os.Getenv("HOME"), ".config")
	}

	return filepath.Join(base, projectName)
}

func findOrCreateConfigDir(projectName string) (string, error) {
	folder := configDir(projectName)

	err := os.MkdirAll(folder, 0o755)
	if err != nil {
		return "", err
	}

	return folder, nil
}

func loadUserConfigWithDefaults(configDir string) (*UserConfig, error) {
	config := GetDefaultConfig()

	return loadUserConfig(configDir, &config)
}

func loadUserConfig(configDir string, base *UserConfig) (*UserConfig, error) {
	fileName := filepath.Join(configDir, "config.yml")

	if _, err := os.Stat(fileName); err != nil {
		if os.IsNotExist(err) {
			file, err := os.Create(fileName)
			if err != nil {
				return nil, err
			}
			file.Close()
		} else {
			return nil, err
		}
	}

	content, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	// goccy/go-yaml zeroes the target for a document with nothing in it,
	// which is what a fresh install's config file is.
	var document map[string]any
	if err := yaml.Unmarshal(content, &document); err != nil {
		return nil, err
	}

	if len(document) == 0 {
		return base, nil
	}

	if err := yaml.Unmarshal(content, base); err != nil {
		return nil, err
	}

	return base, nil
}

// ReloadUserConfig re-reads the config file, layered over the defaults again
// so that a removed key reverts to its default.
func (c *AppConfig) ReloadUserConfig() error {
	userConfig, err := loadUserConfigWithDefaults(c.ConfigDir)
	if err != nil {
		return err
	}

	c.UserConfig = userConfig

	return nil
}

// ConfigFilename returns the filename of the current config file
func (c *AppConfig) ConfigFilename() string {
	return filepath.Join(c.ConfigDir, "config.yml")
}

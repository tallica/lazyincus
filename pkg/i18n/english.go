package i18n

// TranslationSet is a set of localised strings. For this MVP, English is the
// only supported language.
type TranslationSet struct {
	NotEnoughSpace                   string
	MainTitle                        string
	Navigate                         string
	Menu                             string
	MenuTitle                        string
	Execute                          string
	Toggle                           string
	ToggleAll                        string
	Apply                            string
	OpenWhatChanged                  string
	Scroll                           string
	Close                            string
	Submit                           string
	SwitchList                       string
	Quit                             string
	ErrorTitle                       string
	OpenConfig                       string
	EditConfig                       string
	ConfirmQuit                      string
	ErrorOccurred                    string
	CannotReachDaemonError           string
	ConnectionLost                   string
	ConnectionLostTitle              string
	CannotAttachStoppedInstanceError string
	CannotAttachAppContainerError    string
	CannotExecStoppedInstanceError   string
	CannotAccessIncusSocketError     string

	Cancel                       string
	Remove                       string
	HideStopped                  string
	ToggleStackInstances         string
	HideUnmanagedNetworks        string
	PruneImages                  string
	PruneImagesTitle             string
	PruneCachedImages            string
	PruneUnusedImages            string
	ConfirmPruneImages           string
	NothingToPrune               string
	VolumeSizeUnknown            string
	UsedByNothing                string
	ImageUsersUnknown            string
	CheckImageUpdates            string
	CheckingImagesStatus         string
	NoImagesToCheck              string
	ImageUpdatesSummary          string
	UpstreamNewer                string
	UpstreamCurrent              string
	ShowUsers                    string
	InstancesUsing               string
	NothingUses                  string
	EditInEditor                 string
	EditFile                     string
	EditFilePrompt               string
	EditFileHint                 string
	TypedCommand                 string
	TypedCommandTitle            string
	TypedCommandHint             string
	NoCompletions                string
	TypedComposeCommand          string
	TypedComposeCommandTitle     string
	Rename                       string
	RenameInstancePrompt         string
	RenameHint                   string
	RenamingStatus               string
	RenameSnapshotPrompt         string
	NewInstanceFromSnapshot      string
	NewInstancePrompt            string
	NewInstanceHint              string
	CopyingStatus                string
	CannotCopyVolumeSnapshot     string
	CannotCopyComposeSnapshot    string
	StopToRename                 string
	EditDescription              string
	EditDescriptionPrompt        string
	EditDescriptionHint          string
	CannotEditUnmanagedNetwork   string
	ACLsTitle                    string
	NoACLs                       string
	NoACLsUnmanaged              string
	ACLIngress                   string
	ACLEgress                    string
	ForwardsTitle                string
	NoForwards                   string
	NoForwardsUnmanaged          string
	CannotListForwards           string
	CannotSnapshotInstanceVolume string
	LeasesTitle                  string
	StateTitle                   string
	NoLeases                     string
	NoLeasesUnmanaged            string
	CannotListLeases             string
	CannotReadNetworkState       string
	ForceStop                    string
	MustForceToRemove            string
	Confirm                      string
	Return                       string
	FocusMain                    string
	LcFilter                     string
	LcSearch                     string
	StopInstance                 string
	DeleteInstance               string
	ForceStopInstance            string
	RestartingStatus             string
	StartingStatus               string
	StoppingStatus               string
	RecreatingStatus             string
	Recreate                     string
	UpdateInstanceImages         string
	NoNewerInstanceImages        string
	UpdateInstancesSnapshots     string
	UpdateInstancesLeftOut       string
	ConfirmUpdateInstances       string
	ConfirmRecreateCurrent       string
	ConfirmRecreatePulled        string
	RecreateNoSource             string
	RecreateSnapshots            string
	RecreateNotOCI               string
	RecreateComposeInstance      string
	PausingStatus                string
	ResumingStatus               string
	RemovingStatus               string
	ForceRemovingStatus          string
	Stop                         string
	Pause                        string
	Restart                      string
	Start                        string
	PreviousContext              string
	NextContext                  string
	Attach                       string
	ViewLogs                     string
	ExecShell                    string
	CopiedToClipboard            string
	SentToTerminalClipboard      string
	Copy                         string
	CopyMenuTitle                string
	NothingToCopy                string
	CopyName                     string
	CopyAllAddresses             string
	CopyFingerprint              string
	CopyAlias                    string
	CopyPool                     string
	CopyProject                  string
	CopyDirectory                string
	CopySnapshotRef              string
	CopyURL                      string
	InstanceTitle                string
	InstancesTitle               string
	ImagesTitle                  string
	ResourcesTitle               string
	PreviousList                 string
	NextList                     string
	NoImages                     string
	DeleteImage                  string
	NewSnapshot                  string
	RestoreSnapshot              string
	RestoreSnapshotShort         string
	DeleteSnapshot               string
	SnapshotNamePrompt           string
	SnapshotOptionsTitle         string
	SnapshotFocusName            string
	SnapshotExpiryField          string
	SnapshotStatefulField        string
	SnapshotSwitchFocusHint      string
	SnapshotChangeHint           string
	SnapshotSubmitHint           string
	SnapshotChangeValue          string
	SnapshotCreate               string
	SnapshottingStatus           string
	ToggleAllSnapshots           string
	AllSnapshotsLabel            string
	RestoringStatus              string
	LoadingStatus                string
	Loading                      string
	ConnectingStatus             string
	UnknownRemote                string
	VolumesTitle                 string
	NoVolumes                    string
	DeleteVolume                 string
	CannotDeleteManagedVolume    string
	NetworksTitle                string
	ProfilesTitle                string
	ImagesShort                  string
	VolumesShort                 string
	NetworksShort                string
	ProfilesShort                string
	NoProfiles                   string
	DevicesTitle                 string
	NoDevices                    string
	DeleteProfile                string
	CannotDeleteDefaultProfile   string
	InProject                    string
	CannotDeleteInUse            string
	VolumeNamed                  string
	NetworkNamed                 string
	ProfileNamed                 string
	NoNetworks                   string
	DeleteNetwork                string

	ComposeTitle                  string
	StacksTitle                   string
	TitleCount                    string
	NoStacks                      string
	NoStackSelected               string
	AddStack                      string
	RemoveStack                   string
	EditStack                     string
	EditStackPrompt               string
	EditStackHint                 string
	SavingStatus                  string
	CannotEditLocalStack          string
	EditComposeFile               string
	AddStackPrompt                string
	AddStackHint                  string
	AddingStackStatus             string
	StackAlreadyListed            string
	StackNotComposeProject        string
	CannotRemoveLocalStack        string
	ConfirmRemoveStack            string
	ConfirmRemoveSavedLocalStack  string
	StackNotRunning               string
	EndpointsTitle                string
	UsageTitle                    string
	DriftTitle                    string
	StackListedLocal              string
	StackNotListed                string
	StackListedSaved              string
	ServicesTitle                 string
	ServicesTitleProject          string
	NoServices                    string
	ServiceNotRunning             string
	ServiceNotInComposeFile       string
	ServiceMultipleInstances      string
	ServiceReplicaHeading         string
	ServiceInstanceHeading        string
	StandaloneInstancesTitle      string
	InfoTitle                     string
	ComposeTargetService          string
	OnRemote                      string
	FailedOnTerminal              string
	ComposeTargetProject          string
	ComposeUp                     string
	ComposeRecreate               string
	ComposeRecreateMenuTitle      string
	ComposeRecreatePullOption     string
	ComposeDown                   string
	ComposeKill                   string
	ComposeBuild                  string
	ComposePull                   string
	ComposeLogs                   string
	ComposeStartWithDeps          string
	ComposeStartOnly              string
	ComposeDownMenuTitle          string
	ComposeStartMenuTitle         string
	ComposeServiceScoped          string
	ComposeDownOption             string
	ComposeDownWithVolumesOption  string
	ConfirmComposeDown            string
	ConfirmComposeDownWithVolumes string
	ConfirmComposeRecreate        string
	ConfirmComposeRecreatePull    string
	ComposeUpdateImages           string
	ComposeUpdateImagesTitle      string
	ConfirmComposeUpdateImages    string
	NoNewerImages                 string
	BeaconRebuilt                 string
	ConfirmComposeBumpTags        string
	ComposeBumpTagsFailed         string
	ConfirmComposeStop            string
	ConfirmComposeKill            string

	CannotDeleteUnmanagedNetwork string
	NoInstances                  string
	NoSnapshots                  string
	PressEnterToReturn           string
	ExitShellToReturn            string

	LogsTitle         string
	ConfigTitle       string
	EnvTitle          string
	SnapshotsTitle    string
	TopTitle          string
	MonitorTitle      string
	StoragePoolsTitle string
	NothingToDisplay  string

	MonitorWaiting      string
	MonitorDisconnected string
	NoRunningInstances  string
	NoStoragePools      string

	CannotListProcesses                string
	CannotListProcessesStoppedInstance string

	No        string
	YesAlways string
	Yes       string

	LcNextScreenMode        string
	LcPrevScreenMode        string
	LcToggleExpandSidePanel string

	FilterPrompt string
	SearchPrompt string
	// MatchOf takes the current match's number and how many there are.
	MatchOf   string
	NoMatches string

	NextPanel string
	PrevPanel string

	// FocusPanel takes the panel's lowercased title, e.g. "instances".
	FocusPanel    string
	SwitchProject string
	ProjectsTitle string
	SwitchRemote  string
	// SwitchToRemote is the palette's, on one remote.
	SwitchToRemote string
	RemotesTitle   string
	NoRemotes      string
	AllProjects    string

	ReadOnly        string
	ReadOnlyRemote  string
	ReadOnlySession string
	NoStacksHere    string

	RemoteChangedSinceAsked string

	CommandPalette         string
	CommandPaletteTitle    string
	CommandPalettePrompt   string
	CommandPaletteGlobal   string
	PaletteItemGone        string
	PaletteSelectionGone   string
	CommandPaletteHint     string
	CommandPaletteItemHint string

	BackupsTitle           string
	BackupsTitleProject    string
	BackupsShort           string
	SnapshotsShort         string
	NoBackups              string
	BackupsUnavailable     string
	NewBackup              string
	BackupNamePrompt       string
	BackupNameHint         string
	BackupModeMenuTitle    string
	BackupStopped          string
	BackupLive             string
	DeleteBackup           string
	PruneBackups           string
	PruneBackupsPrompt     string
	PruneBackupsHint       string
	PruneNotANumber        string
	ConfirmPruneBackups    string
	NoBackupsToPrune       string
	ConfirmRestoreBackup   string
	RestoreBackup          string
	RestoreBackupMenuTitle string
	RestoreWholeStack      string
	RestoreService         string
	VerifyBackup           string
	VerifyingStatus        string
	BackupVerifiedOK       string
	BackupVerifyProblems   string
	BackupNotVerified      string
	BackupOf               string

	OperationsTitle         string
	NoOperations            string
	NoOperationsShown       string
	OperationsFailedOnly    string
	OperationsSucceededOnly string
	OperationsHint          string
	OperationTitle          string
	OperationResources      string
	OperationMetadata       string
	OperationsRunning       string
	OperationsFailed        string
	OperationNotCancellable string
	ConfirmCancelOperation  string
	CancellingStatus        string

	ShowWarnings         string
	WarningsTitle        string
	WarningTitle         string
	WarningsHint         string
	NoWarnings           string
	WarningsCount        string
	WarningCount         string
	WarningServerWide    string
	ConfirmDeleteWarning string
	AcknowledgingStatus  string

	DockTitle        string
	FocusDock        string
	Dock             string
	ShowCommandDock  string
	ShowDock         string
	HideCommandDock  string
	StopOrCloseRun   string
	RerunCommand     string
	CopyOutput       string
	OutputOf         string
	PreviousRun      string
	NextRun          string
	RunRunning       string
	RunStopping      string
	RunStopped       string
	FollowStopped    string
	RunExit          string
	RunNotStarted    string
	RunFailedOn      string
	EarlierLines     string
	StackBusy        string
	TooManyRuns      string
	ConfirmStopRun   string
	ConfirmRerun     string
	QuitWhileRunning string
	QuitWait         string
	QuitInterrupt    string
	WaitingToQuit    string

	SwitchCommand      string
	DockSwitcherPrompt string
}

func englishSet() TranslationSet {
	return TranslationSet{
		RestartingStatus:         "restarting",
		StartingStatus:           "starting",
		StoppingStatus:           "stopping",
		RecreatingStatus:         "recreating",
		Recreate:                 "recreate from its OCI image",
		UpdateInstanceImages:     "update to a newer build or tag",
		NoNewerInstanceImages:    "no OCI container here has a newer image build or tag to take",
		UpdateInstancesSnapshots: "Incus only recreates an instance without snapshots, and every one here with something newer has some (%s): delete them from the Snapshots panel (d) first.",
		UpdateInstancesLeftOut:   "left out, with snapshots: %s",
		ConfirmUpdateInstances:   "Are you sure you want to recreate %s? Each root disk is replaced with a fresh pull, which can't be undone; config, devices and volumes stay. Running instances are stopped and started again, paused ones paused again after.",
		ConfirmRecreateCurrent:   "Are you sure you want to recreate %s from the %s it runs? Its root disk is replaced with a fresh copy of the image, which can't be undone; config, devices and volumes stay. A running instance is stopped and started again, a paused one paused again after.",
		ConfirmRecreatePulled:    "Are you sure you want to recreate %s from a fresh pull of %s? Its root disk is replaced, which can't be undone; config, devices and volumes stay. A running instance is stopped and started again, a paused one paused again after.",
		RecreateNoSource:         "%s can't be recreated: %v",
		RecreateSnapshots:        "Incus only recreates an instance without snapshots, and %s has %d: delete them from the Snapshots panel (d) first.",
		RecreateNotOCI:           "only an OCI container can be recreated from its image",
		RecreateComposeInstance:  "a compose service's instance: U on Services recreates it",
		PausingStatus:            "pausing",
		ResumingStatus:           "resuming",
		RemovingStatus:           "removing",
		ForceRemovingStatus:      "stopping and deleting",

		ErrorOccurred:                    "An error occurred! Please create an issue at https://github.com/tallica/lazyincus/issues",
		CannotReachDaemonError:           "Can't reach the Incus daemon: %v\nCheck that it's running, and that --remote, INCUS_REMOTE or the CLI's default-remote names the one you meant.",
		ConnectionLost:                   "Lost the connection to '%s'.\n\nStill trying - this closes itself once the daemon answers again.",
		ConnectionLostTitle:              "Connection lost",
		CannotAttachStoppedInstanceError: "You cannot attach to a stopped instance's console, you need to start it first (which you can do with the 'S' key)",
		CannotAttachAppContainerError:    "An OCI application container runs its image's entrypoint rather than an init system, so it has no console to attach to. Its output is the Logs tab ('m'), and 'E' gets you a shell.",
		CannotExecStoppedInstanceError:   "You cannot exec into a stopped instance, you need to start it first (which you can do with the 'S' key)",
		CannotAccessIncusSocketError:     "Can't access the incus socket.\nRun lazyincus as a user in the 'incus' group, or read https://linuxcontainers.org/incus/docs/main/installing/",

		Confirm: "Confirm",

		Return:                       "return",
		FocusMain:                    "focus main panel",
		LcFilter:                     "filter list",
		LcSearch:                     "search (n/N: next/previous match)",
		Navigate:                     "navigate",
		Execute:                      "execute",
		Toggle:                       "tick",
		ToggleAll:                    "tick all / none",
		Apply:                        "apply",
		OpenWhatChanged:              "open what changed",
		Close:                        "close",
		Submit:                       "submit",
		SwitchList:                   "switch list",
		Quit:                         "quit",
		Menu:                         "menu",
		MenuTitle:                    "Menu",
		Scroll:                       "scroll",
		OpenConfig:                   "open lazyincus config",
		EditConfig:                   "edit lazyincus config",
		Cancel:                       "cancel",
		Remove:                       "delete",
		HideStopped:                  "show/hide stopped instances",
		ToggleStackInstances:         "show/hide the stacks' instances",
		HideUnmanagedNetworks:        "show/hide host interfaces",
		PruneImages:                  "prune unused images",
		PruneImagesTitle:             "Prune images",
		PruneCachedImages:            "unused cached images (%d, %s)",
		PruneUnusedImages:            "every unused image (%d, %s)",
		ConfirmPruneImages:           "Delete these %d images (%s)? Nothing was created from them.\n\n%s",
		NothingToPrune:               "No images to prune.",
		VolumeSizeUnknown:            "unknown - the pool's driver doesn't report it",
		UsedByNothing:                "nothing",
		ImageUsersUnknown:            "unknown - the instances couldn't be listed",
		CheckImageUpdates:            "check OCI images for a newer build of their tag",
		CheckingImagesStatus:         "checking registries",
		NoImagesToCheck:              "No OCI image in use was pulled from a registry.",
		ImageUpdatesSummary:          "%d with a newer build, %d current, %d couldn't be checked",
		UpstreamNewer:                "the tag has a newer build",
		UpstreamCurrent:              "current",
		ShowUsers:                    "show the instances using it",
		InstancesUsing:               "Instances using %s",
		NothingUses:                  "No instance uses %s.",
		EditInEditor:                 "edit config in $EDITOR",
		EditFile:                     "edit a file in $EDITOR",
		EditFilePrompt:               "Edit a file in %s",
		EditFileHint:                 "enter to edit · esc to cancel",
		TypedCommand:                 "run an incus command",
		TypedCommandTitle:            "incus",
		TypedCommandHint:             "tab to complete · enter to run · esc to cancel",
		NoCompletions:                "nothing to complete",
		TypedComposeCommand:          "run an incus-compose command",
		TypedComposeCommandTitle:     "incus-compose: %s",
		Rename:                       "rename",
		RenameInstancePrompt:         "Rename %s",
		RenameHint:                   "enter to rename · esc to cancel",
		RenamingStatus:               "renaming",
		RenameSnapshotPrompt:         "Rename snapshot %s of %s",
		NewInstanceFromSnapshot:      "new instance from snapshot",
		NewInstancePrompt:            "New instance from snapshot %s of %s",
		NewInstanceHint:              "enter to create · esc to cancel",
		CopyingStatus:                "copying",
		CannotCopyVolumeSnapshot:     "Only an instance's snapshot makes a new instance.",
		CannotCopyComposeSnapshot:    "%s belongs to a compose stack: a copy would keep its service label and join the service. Copy it with `incus copy` and change the label.",
		EditDescription:              "edit description",
		EditDescriptionPrompt:        "Description of %s",
		EditDescriptionHint:          "enter to save, empty to clear · esc to cancel",
		StopToRename:                 "Incus renames only a stopped instance. Stop %s, rename it to %s and start it again?",
		CannotEditUnmanagedNetwork:   "Only networks Incus manages have a config to edit.",
		ACLsTitle:                    "ACLs",
		NoACLs:                       "No ACLs apply to this network, on it or on the NICs using it.",
		NoACLsUnmanaged:              "Only networks Incus manages take ACLs.",
		ACLIngress:                   "Ingress",
		ACLEgress:                    "Egress",
		ForwardsTitle:                "Forwards",
		NoForwards:                   "No forwards on this network.",
		NoForwardsUnmanaged:          "Only networks Incus manages have forwards.",
		CannotListForwards:           "Could not list the network's forwards.",
		CannotSnapshotInstanceVolume: "Only custom volumes take snapshots here: an instance's own volumes are snapshotted with the instance.",
		LeasesTitle:                  "Leases",
		StateTitle:                   "State",
		NoLeases:                     "No leases",
		NoLeasesUnmanaged:            "Only networks Incus manages hand out leases.",
		CannotListLeases:             "Could not list the network's leases.",
		CannotReadNetworkState:       "Could not read the network's state.",
		ForceStop:                    "force stop",
		MustForceToRemove:            "This instance is still running, so Incus refused to delete it. Stop it and delete it anyway?",
		Stop:                         "stop",
		Pause:                        "pause/resume",
		Restart:                      "restart",
		Start:                        "start",
		PreviousContext:              "previous tab",
		NextContext:                  "next tab",
		Attach:                       "attach to console",
		ViewLogs:                     "view logs",
		ExecShell:                    "exec shell",
		CopiedToClipboard:            "copied to clipboard:",
		SentToTerminalClipboard:      "sent to the terminal's clipboard:",
		Copy:                         "copy name, address…",
		CopyMenuTitle:                "Copy",
		NothingToCopy:                "Nothing to copy.",
		CopyName:                     "name",
		CopyAllAddresses:             "all addresses",
		CopyFingerprint:              "fingerprint",
		CopyAlias:                    "alias",
		CopyPool:                     "pool",
		CopyProject:                  "project",
		CopyDirectory:                "directory",
		CopySnapshotRef:              "owner/snapshot",
		CopyURL:                      "URL",

		MainTitle:                    "Main",
		InstanceTitle:                "Instance",
		InstancesTitle:               "Instances",
		ErrorTitle:                   "Error",
		LogsTitle:                    "Logs",
		ConfigTitle:                  "Config",
		EnvTitle:                     "Env",
		ImagesTitle:                  "Images",
		ResourcesTitle:               "Resources",
		PreviousList:                 "previous list",
		NextList:                     "next list",
		NoImages:                     "No images",
		DeleteImage:                  "Are you sure you want to delete image %s?",
		NewSnapshot:                  "new snapshot",
		ToggleAllSnapshots:           "show every instance's snapshots / the selected one's",
		AllSnapshotsLabel:            "all",
		RestoreSnapshot:              "Are you sure you want to restore %s to snapshot %s? Anything changed since is lost.",
		RestoreSnapshotShort:         "restore snapshot",
		DeleteSnapshot:               "Are you sure you want to delete snapshot %s of %s?",
		SnapshotNamePrompt:           "New snapshot of %s",
		SnapshotOptionsTitle:         "Options",
		SnapshotFocusName:            "back to name",
		SnapshotExpiryField:          "Expires in",
		SnapshotStatefulField:        "Stateful",
		SnapshotSwitchFocusHint:      "<tab> to toggle focus",
		SnapshotChangeHint:           "<← →> to change",
		SnapshotSubmitHint:           "<enter> or <ctrl+s> to create",
		SnapshotChangeValue:          "change value",
		SnapshotCreate:               "create",
		SnapshottingStatus:           "snapshotting",
		RestoringStatus:              "restoring",
		LoadingStatus:                "loading",
		Loading:                      "Loading…",
		ConnectingStatus:             "connecting",
		UnknownRemote:                "no remote %q in the incus CLI's config - renamed or removed?",
		VolumesTitle:                 "Volumes",
		NoVolumes:                    "No volumes",
		DeleteVolume:                 "Are you sure you want to delete volume %s?",
		NetworksTitle:                "Networks",
		ProfilesTitle:                "Profiles",
		ImagesShort:                  "Img",
		VolumesShort:                 "Vol",
		NetworksShort:                "Net",
		ProfilesShort:                "Prof",
		NoProfiles:                   "No profiles",
		DevicesTitle:                 "Devices",
		NoDevices:                    "The profile hands out no devices.",
		DeleteProfile:                "Are you sure you want to delete profile %s?",
		CannotDeleteDefaultProfile:   "A project's default profile can't be deleted: Incus keeps one in every project.",
		InProject:                    "%s in project %s",
		CannotDeleteInUse:            "%s is still in use (used by: %d), and Incus won't delete it until nothing uses it. u lists the instances using it.",
		VolumeNamed:                  "Volume %s",
		NetworkNamed:                 "Network %s",
		ProfileNamed:                 "Profile %s",
		NoNetworks:                   "No networks",
		DeleteNetwork:                "Are you sure you want to delete network %s?",
		CannotDeleteManagedVolume:    "Only custom volumes can be deleted. This one belongs to an instance or image, and goes away with it.",
		CannotDeleteUnmanagedNetwork: "Only managed networks can be deleted. This one is a host interface Incus doesn't control.",

		ComposeTitle:                 "Compose",
		StacksTitle:                  "Stacks",
		TitleCount:                   "%s (%d)",
		NoStacks:                     "No stacks - press 'a' to add a compose project's directory.",
		NoStackSelected:              "No stack selected - add one to the Stacks panel with 'a'.",
		AddStack:                     "add stack",
		RemoveStack:                  "remove stack from the list",
		EditStack:                    "edit stack's directory",
		EditStackPrompt:              "Edit stack: directory",
		EditStackHint:                "enter to save · esc to cancel",
		SavingStatus:                 "saving",
		CannotEditLocalStack:         "%s is the stack lazyincus started with, from the working directory or -P. It isn't saved, so there's nothing to edit: start lazyincus elsewhere, or add the directory with 'a'.",
		EditComposeFile:              "edit compose file in $EDITOR",
		AddStackPrompt:               "Add stack: directory",
		AddStackHint:                 "enter to add · esc to cancel",
		AddingStackStatus:            "adding stack",
		StackAlreadyListed:           "%s is already listed.",
		StackNotComposeProject:       "%s isn't a compose project incus-compose can read:\n\n%v",
		CannotRemoveLocalStack:       "%s is the stack lazyincus started with, from the working directory or -P. It isn't saved, so there's nothing to remove.",
		ConfirmRemoveStack:           "Remove stack %s (%s) from the list? Nothing in it is stopped or deleted.",
		ConfirmRemoveSavedLocalStack: "Forget the saved entry for stack %s (%s)? It stays listed while lazyincus starts in its directory or with -P. Nothing in it is stopped or deleted.",
		StackNotRunning:              "Nothing is running in this stack - press 'u' to bring it up.",
		EndpointsTitle:               "Endpoints",
		UsageTitle:                   "Usage",
		DriftTitle:                   "Drift",
		StackListedLocal:             "at startup (working directory or -P)",
		StackNotListed:               "not listed",
		StackListedSaved:             "saved in state.yml",

		ServicesTitle:                 "Services",
		ServicesTitleProject:          "Services (%s)",
		NoServices:                    "No services",
		ServiceNotRunning:             "Nothing is running for this service - press 'u' to bring it up.",
		ServiceNotInComposeFile:       "This service is no longer in the compose file.",
		ServiceMultipleInstances:      "This service runs more than one replica. Select one in the list to see this tab for it.",
		ServiceReplicaHeading:         "Replica %d of %d · %s",
		ServiceInstanceHeading:        "Instance · %s",
		StandaloneInstancesTitle:      "Standalone Instances",
		InfoTitle:                     "Info",
		ComposeTargetService:          "service %s",
		OnRemote:                      "%s on %s",
		FailedOnTerminal:              "%s - what it printed went by on the terminal",
		ComposeTargetProject:          "project %s",
		ComposeServiceScoped:          "%s service",
		ComposeUp:                     "bring up",
		ComposeRecreate:               "recreate",
		ComposeRecreateMenuTitle:      "Recreate",
		ComposeRecreatePullOption:     "pull & recreate",
		ComposeDown:                   "bring down",
		ComposeKill:                   "kill",
		ComposeBuild:                  "build",
		ComposePull:                   "pull",
		ComposeLogs:                   "logs --follow",
		ComposeStartWithDeps:          "start %s with %s",
		ComposeStartOnly:              "start %s only",
		ComposeDownMenuTitle:          "Down",
		ComposeStartMenuTitle:         "Start",
		ComposeDownOption:             "down",
		ComposeDownWithVolumesOption:  "down --volumes",
		ConfirmComposeDown:            "Are you sure you want to bring down %s?",
		ConfirmComposeDownWithVolumes: "Are you sure you want to bring down %s and delete its volumes?",
		ConfirmComposeRecreate:        "Are you sure you want to recreate %s? Running instances will be replaced.",
		ConfirmComposeRecreatePull:    "Are you sure you want to pull the latest images and recreate %s? Running instances will be replaced.",
		ComposeUpdateImages:           "update images to a newer build or tag",
		ComposeUpdateImagesTitle:      "Update images",
		ConfirmComposeUpdateImages:    "Are you sure you want to pull the newer images of %s and recreate them? Running instances will be replaced.",
		NoNewerImages:                 "no service of %s has a newer image build or tag",
		BeaconRebuilt:                 "newer build (incus-beacon)",
		ConfirmComposeBumpTags:        "Are you sure you want to edit the compose file to move %s, then pull the newer images of %s and recreate them? Running instances will be replaced.",
		ComposeBumpTagsFailed:         "Not every newer tag could go into the compose file, so those services weren't recreated: %v",
		ConfirmComposeStop:            "Are you sure you want to stop %s?",
		ConfirmComposeKill:            "Are you sure you want to force stop %s?",

		SnapshotsTitle:    "Snapshots",
		TopTitle:          "Top",
		MonitorTitle:      "Monitor",
		StoragePoolsTitle: "Storage Pools",

		MonitorWaiting:      "Waiting for events…",
		MonitorDisconnected: "Event stream disconnected: %s",
		NoRunningInstances:  "No running instances",
		NoStoragePools:      "No storage pools",

		NothingToDisplay:                   "Nothing to display",
		CannotListProcesses:                "Could not list processes.\n\n`ps` has to exist inside the instance, and a VM also\nneeds the Incus guest agent running.",
		CannotListProcessesStoppedInstance: "You cannot list the processes of a stopped instance (start it with the 'S' key)",

		NoInstances: "No instances",
		NoSnapshots: "No snapshots",

		ConfirmQuit:        "Are you sure you want to quit?",
		StopInstance:       "Are you sure you want to stop instance %s?",
		DeleteInstance:     "Are you sure you want to delete instance %s?",
		ForceStopInstance:  "Are you sure you want to force stop instance %s?",
		NotEnoughSpace:     "Not enough space to render panels",
		PressEnterToReturn: "Press enter to return to lazyincus (this prompt can be disabled in your config by setting `gui.returnImmediately: true`)",
		ExitShellToReturn:  "Exit the shell to return to lazyincus",

		No:        "no",
		YesAlways: "yes, don't ask again",
		Yes:       "yes",

		LcNextScreenMode:        "next screen mode (normal/half/fullscreen)",
		LcPrevScreenMode:        "prev screen mode",
		LcToggleExpandSidePanel: "expand/collapse the focused side panel",

		FilterPrompt: "filter",
		SearchPrompt: "search",
		MatchOf:      "%d of %d",
		NoMatches:    "no matches",

		NextPanel:      "next panel",
		PrevPanel:      "previous panel",
		FocusPanel:     "focus %s panel",
		SwitchProject:  "switch project",
		ProjectsTitle:  "Projects",
		SwitchRemote:   "switch remote",
		SwitchToRemote: "switch to this remote",
		RemotesTitle:   "Remotes",
		NoRemotes:      "No remotes",
		AllProjects:    "all projects",

		ReadOnly:        "read-only",
		ReadOnlyRemote:  "%s is read-only in the config, so lazyincus changes nothing there.",
		ReadOnlySession: "lazyincus was started with --read-only, so it changes nothing.",
		NoStacksHere:    "no OCI, no stacks",

		RemoteChangedSinceAsked: "That was asked on %s and the session is on %s now, so nothing was sent.",

		CommandPalette:         "command palette",
		CommandPaletteTitle:    "Commands",
		CommandPalettePrompt:   "run",
		CommandPaletteGlobal:   "global",
		PaletteItemGone:        "%s isn't listed any more.",
		PaletteSelectionGone:   "%s isn't selected any more, so nothing was done.",
		CommandPaletteHint:     "enter: run, tab: an item's actions, esc: close",
		CommandPaletteItemHint: "enter: run, esc: close",

		BackupsTitle:           "Backups",
		BackupsTitleProject:    "Backups (%s)",
		BackupsShort:           "Bak",
		SnapshotsShort:         "Snap",
		NoBackups:              "No backups - take one with 'n'.",
		BackupsUnavailable:     "Couldn't list backups: %s",
		NewBackup:              "new backup",
		BackupNamePrompt:       "Name for the backup of %s",
		BackupNameHint:         "optional - enter to go on",
		BackupModeMenuTitle:    "Back up %s",
		BackupStopped:          "stop services, back up, start them again",
		BackupLive:             "back up while running (--live, crash-consistent)",
		DeleteBackup:           "Are you sure you want to delete the backup taken at %s?",
		PruneBackups:           "delete all but the newest",
		PruneBackupsPrompt:     "Keep how many of %s's newest backups?",
		PruneBackupsHint:       "the rest are deleted",
		PruneNotANumber:        "%q isn't a number of backups to keep.",
		ConfirmPruneBackups:    "Are you sure you want to delete %d of %s's backups, keeping the newest %d?",
		NoBackupsToPrune:       "%s has %d backups, so keeping %d deletes none.",
		ConfirmRestoreBackup:   "This overwrites %s with the backup taken at %s. Everything written since is lost. Continue?",
		RestoreBackup:          "restore",
		RestoreBackupMenuTitle: "Restore from %s",
		RestoreWholeStack:      "every volume of %s",
		RestoreService:         "%s's volumes only",
		VerifyBackup:           "verify",
		VerifyingStatus:        "verifying",
		BackupVerifiedOK:       "ok",
		BackupVerifyProblems:   "%d not ok",
		BackupNotVerified:      "not verified - press 'v'",
		BackupOf:               "backup of %s",

		OperationsTitle:         "Operations",
		NoOperations:            "No operations - they're listed as they run",
		NoOperationsShown:       "No %s operations - f shows the rest",
		OperationsFailedOnly:    "failed",
		OperationsSucceededOnly: "succeeded",
		OperationsHint:          "f: failed/succeeded/all, d: cancel, enter: details",
		OperationTitle:          "Operation",
		OperationResources:      "Resources",
		OperationMetadata:       "Metadata",
		OperationsRunning:       "%d running",
		OperationsFailed:        "%d failed",
		OperationNotCancellable: "%s can't be cancelled.",
		ConfirmCancelOperation:  "Are you sure you want to cancel %s?",
		CancellingStatus:        "cancelling",

		ShowWarnings:         "operations and warnings",
		WarningsTitle:        "Warnings",
		WarningTitle:         "Warning",
		WarningsHint:         "a: acknowledge, d: delete, enter: details",
		NoWarnings:           "No warnings",
		WarningsCount:        "%d warnings",
		WarningCount:         "1 warning",
		WarningServerWide:    "the server's",
		ConfirmDeleteWarning: "Are you sure you want to delete this warning? The daemon raises it again if its cause persists.",
		AcknowledgingStatus:  "acknowledging",

		DockTitle:        "Commands",
		FocusDock:        "focus the command dock",
		Dock:             "dock",
		ShowCommandDock:  "show the command dock",
		ShowDock:         "show dock",
		HideCommandDock:  "hide the command dock",
		StopOrCloseRun:   "stop the command, or close its tab",
		RerunCommand:     "run the command again",
		CopyOutput:       "copy the command's output",
		OutputOf:         "output of %s",
		PreviousRun:      "previous command",
		NextRun:          "next command",
		RunRunning:       "running %s",
		RunStopping:      "stopping",
		RunStopped:       "✗ stopped",
		FollowStopped:    "✓ stopped",
		RunExit:          "✗ exit %d",
		RunNotStarted:    "✗ not started",
		RunFailedOn:      "%s failed on %s",
		EarlierLines:     "… %d earlier lines",
		StackBusy:        "`%s` is still running on %s",
		TooManyRuns:      "%d commands are already running: wait for one to end, or stop one with d in the dock (t)",
		ConfirmStopRun:   "Stop %s? Operations already sent to the daemon carry on.",
		ConfirmRerun:     "Run `%s` again? Stack %s, on %s.",
		QuitWhileRunning: "Commands are still running",
		QuitWait:         "wait for them to end, then quit",
		QuitInterrupt:    "interrupt them and quit",
		WaitingToQuit:    "waiting for the commands to end",

		SwitchCommand:      "go to a command",
		DockSwitcherPrompt: "go to",
	}
}

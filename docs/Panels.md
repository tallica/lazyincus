# Panels

What each side panel lists, the columns it shows, its main-panel tabs and
what its keys do. The rule they all derive from — `newPanels()`, and
what adding a panel takes — is in [CLAUDE.md](../CLAUDE.md#panels);
the keys as a user meets them are in [README.md](../README.md#usage).

## Confirmations

A prompt that stops, deletes or restores something names the item's
project whenever its list holds more than one project's (`qualified`): the
same image alias, profile name or instance name can exist in several, and
"delete image nginx:alpine?" doesn't say which is about to go. With one
project the name stands alone. One for a stack on another remote than the
session's names that remote too - see [Stacks on other
remotes](#stacks-on-other-remotes). A delete the daemon would refuse (see
[docs/Incus.md](Incus.md)) is said instead of asked; in-use goes by the
listing's `used_by`, which events and the polls keep current, and the
daemon has the last word either way. The recreate confirmations (`U`) also
take `a`, "yes, don't ask again", kept in [`state.yml`](Config.md#state).

## Where an item lives

Every Info tab, and the header of every Config tab that has one, starts
with where the item lives, broadest first
(`presentation.LocationLines`): its remote - always, the footer's being
the session's and not necessarily the
item's - then its project, and for an instance incus-compose made, its
stack and service. incus-compose names the project for the stack, so the
Stack line doesn't repeat the name: it's the directory the stack is
listed from (`stackDirs`, which each Stacks refresh publishes for the
tabs, rendering off the main loop as they do), or "not listed". Which
replica an instance is stays its name's to say, and the replica headings'
on Service Info. A resource is the session's remote, the only one those
panels list. Lines the tab's heading has already said are left out: a
service's instance blocks repeat none of it.

## Copying

`y` on every list but Backups opens a menu of what the item has to copy,
built by `copyMenu` from label/value pairs, each value shown beside its
label so
the menu says what lands on the clipboard; a value the item lacks - a
stopped instance's address - is left out rather than offered empty. A
network's addresses are Incus's `ipv4.address`/`ipv6.address`, the
gateway with its prefix, and labelled as such rather than as the subnet.

## Searching the main panel

`/` with the main panel focused searches whatever tab it shows, with the
panel's own search (`pkg/tui/search.go`): case-insensitive unless the text
has a capital, and found again on every write, so a ticking tab or one
switched to keeps its matches. The prompt is the filter's bottom line, so a
list filter still applied is cleared by it, as the command palette clears
one. Starting a search stops the panel following new output, as scrolling
up does. Focus leaving the main panel ends the search. A list's own filter,
`/` on a list, matches its rows' text the same way, and the [command
dock](#the-command-dock)'s `/` searches its tab on show.

## The command dock

By default (`gui.commandOutput: dock`, [Config.md](Config.md#gui)), the
compose and backup verbs, `G`'s recreate included, run in a pane under the
main panel instead of taking the terminal, so lazyincus stays usable while
they do, and so does `M`, which follows the logs, and a typed `;` line
whose verb is known to end on its own ([Typed commands](#typed-commands)).
Typed `:` lines, shells and editors still take the terminal, and
`gui.commandOutput: terminal` sends everything there.

Each run is a tab, newest first, titled with its verb and target as it
started - `up shop`, with `@remote` for a stack on another remote than the
session's, and numbered as it opens among the open tabs that share its
title - and shown at once, unless the dock is hidden, the focus staying
where it was. The tab on show says how its run is going on the frame's
right: `running 0:12`, `stopping`, `✓ 0:41`, `✗ exit 1` or `✗ stopped`, and
`✓ stopped` for a log follow, which only ends that way; the footer has a
spinner per run going. A tab starts with the command line, then what the
command writes, stdout and stderr together, following new output while
scrolled to the bottom. The command's output is a terminal as wide as the
dock, so incus-compose, from the version after 1.4.2, redraws its progress
in place, in colour; its input isn't, so nothing can prompt. The tab
follows the escape sequences that colour text or redraw whole lines and
strips the rest, cuts a line at 4 KiB, and keeps its last 5 000 lines. The
strip keeps the tab on show whole, cutting or dropping the others.

The dock takes a third of the column, from 5 to 15 rows, and two thirds
while focused; 3 rows, the strip and the last line, in a column under 11;
and nothing in one under 8, the footer's spinner being all that's left. In
full screen (`+`) it's the whole column while focused, and hidden while
main is.

`t` focuses it, while it has a tab, as the footer says, and `esc` goes
back: from main, to main, still showing its list's tab. `t` in the dock
hides it, ending its search, and gives the focus back; `t` again shows and
focuses it. A hidden dock stays hidden through new runs, the footer's
spinner showing them, and across restarts ([Config.md](Config.md#state)).
`[` and `]` switch tabs, the scroll keys scroll the one on show, and `/`,
`n` and `N` search it; switching tabs ends the search. The dock doesn't take
its parent's keys, so `u` there doesn't run `up` again: `x` lists its own.

`T`, from any view while the dock has a tab, lists the tabs newest first,
each with its status as of opening, its title and its command line without
the program's name. Typing filters them by title and that command line,
not by output, and keeps that order; `enter` goes to the tab, showing a
hidden dock and focusing it.

`d` on a running verb asks first, then sends SIGINT to its process group,
which holds whatever the command started too; operations already sent to
the daemon carry on. SIGKILL follows 5 seconds later, or on another `d`.
A following run, `M`'s logs, never ends on its own: `d` stops it without
asking, it takes no stack lock, and nothing is gathered from the daemon
for it. On a finished tab, `d` closes it, and the dock goes with the last
tab.

`r` on a finished tab runs its command again, on the stack and remote it
ran on, wherever the selection and the session are now, and the new run
takes the tab's place. It asks first, naming the command and the remote,
except for a log follow. A read-only remote refuses it, a log follow again
excepted.

`y` copies all the tab holds, command line included: whole lines rather
than what fits the dock, without colours.

One run per stack at a time: incus-compose has no lock of its own, so a
second verb on a stack with one going is refused, naming the verb, until
it ends. Different stacks run side by side, up to 8 at once; a finished
tab stays until closed, or until a new run needs its place. The lock only
holds within one lazyincus.

A verb that fails on the daemon gets its errors written into its tab, as
the [Services](#services) panel gathers them, and the footer says so for a
few seconds; the Error popup opens only when the dock can't be seen. A
non-zero exit with nothing failing on the daemon shows only in the tab's
status, so a dock hidden with `t` comes back on that tab, the focus staying
where it was; a run stopped with `d` doesn't bring it back. That comeback
isn't remembered: the next start still has the dock hidden.

Quitting with a run going always asks: wait for the runs to end, stopping
those that never would on their own, or interrupt them all, as `d` does,
and quit once they've gone. A hangup or SIGTERM interrupts what is still
running too, killing what remains after 5 seconds.

## Typed commands

`:` opens a one-line prompt (`textPrompt`) on any view and runs what's
typed as `incus` with the terminal handed over, then re-reads every
panel: a command can change anything, so this is one action rather than
a panel's. It acts on the side panel in focus - or the last one to have
had focus, pressed from the main panel - running on the remote that
panel's keys act on (`actionRemote`), which is also the one the
read-only check refuses it on, and starting from its selected row's
`--project`, the scope's own where the row names none. The common case is
typing the verb alone: `list` on Stacks lists the selected stack's
project on the stack's own remote. The line is split on whitespace
outside quotes, the delimiters dropped and a backslash kept, and nothing
goes through a shell: a prompt that runs what it's given unconfirmed
takes no pipes or `$(...)`. A leading `incus`, typed out of habit, is
dropped. A line that fails gets the compose verbs' Error popup
([Services](#services)), watching the project it names with `--project`,
or every project when it names none, and leaving `exec`, `console` and
`monitor` unwatched for the reason `logs` is; an error the CLI gets
straight back, with no operation behind it - an instance that doesn't
exist - stays on the terminal, short of `gui.returnImmediately`. Enter on
the seed as it stands runs nothing, and a line that can't be split - an
unclosed quote - is refused
where it stands, saying why, rather than run as other arguments than the
ones typed.

`;` on Stacks and Services is the same prompt for `incus-compose`, run
through `ComposeCmd` in the stack's directory and on its remote, as the
compose verbs are, down to the Error popup when one fails on the daemon
([Services](#services)). On a service the prompt holds ` <service>` with the
cursor before it: most verbs take the service last, and the few that
don't - `config` - lose it to a delete.

In the default dock mode, a `;` line runs in [the
dock](#the-command-dock) when its verb ends on its own and asks nothing:
`ps`, `list`, `config`, `version`, `start`, `stop`, `restart`, `kill`,
`pause`, `unpause`, `down`, `pull`, `build`, `logs`, `up` with `-d`, and
`backup create`, `list`, `delete`, `verify`, or `restore` with `--yes`.
The verb is found past incus-compose's global flags and their values.
Anything else keeps the terminal: an attached `up`, `exec`, `run`, an
alias, or a flag lazyincus doesn't know before the verb or among `up`'s.
Either way the dock's one run per stack holds for the line, except `logs
-f` and `exec`. Its tab is titled as typed, followed by the stack's name
unless the line names the service it was typed on. `:` lines always take
the terminal: the `incus` CLI, aliases included, is too wide to sort.

`tab` completes the word before the cursor. For `:` it asks the `incus`
CLI, through cobra's `__complete`, on the panel's remote - so the verbs,
the flags, and the names the CLI reads off the daemon, as a shell's
completion would have them. For `;` it's incus-compose's verbs, which it
can't be asked for, and then the stack's services. One candidate finishes
the word; several extend it as far as they agree and are listed in place
of the hint, until the line changes.

`↑` and `↓` in either prompt step through the lines it has run before,
newest first, and `↓` past the newest gives back the line being typed.
Typed beyond the prompt's seed, they step only through the lines that
start with what's before the cursor, as zsh's history-beginning-search
does: the verb in front of a service on `;`. The match is on the line as
saved, `--project` and all, so one run from another project's row isn't
among them.
Each binary keeps its own hundred in `history.yml`, a line run again moving
to the newest; a line is saved as typed, so one recalled names its
`--project` or service, while the remote is still the panel's.

## What keeps them current

Two things keep the screen current: the daemon's event stream, which
refreshes a list the moment something changes, and polls, for what no
event reports. Why each event counts, and the daemon's quirks, are in
[docs/Incus.md](Incus.md), "Events"; `eventRefreshes` in
`pkg/tui/events.go` is the full list.

The lists. A burst of events is gathered over 200ms into one refresh, and
an `instance-updated` refreshes at most every 10s.

| List | Refreshed by | Polled |
|---|---|---|
| Instances | `instance-created`, `-deleted`, `-renamed`, `-started`, `-stopped`, `-shutdown`, `-restarted`, `-paused`, `-resumed`, `-restored`, `-migrated`, `instance-agent-started`/`-stopped`, `instance-snapshot-created`/`-deleted`/`-renamed`; `instance-updated`; an operation ending | every 2s, stream or not |
| Stacks | whatever refreshes the instances; a compose verb; another remote connecting, or answering differently | every 10s; once a minute while the stream is open, unless a stack is on another remote |
| Services | whatever refreshes the instances | with the instances, every 2s |
| Snapshots | an instance's come with the instances listing, a volume's with the volumes | with those lists |
| Backups | whatever refreshes the volumes; the stack changing; a backup verb | as Images |
| Images | `image-created`/`-deleted`/`-updated`/`-refreshed`, `image-alias-*`; `instance-created`/`-deleted`/`-renamed`, for the used-by count; `U` or `G` on Instances ending | every 10s; once a minute while the stream is open |
| Volumes | `storage-volume-created`/`-deleted`/`-renamed`/`-updated`/`-restored`, `storage-volume-snapshot-created`/`-deleted`/`-renamed`/`-updated`, `storage-pool-created`/`-deleted`/`-updated`; `instance-created`/`-deleted`/`-renamed`, `instance-updated` | as Images |
| Networks | `network-created`/`-deleted`/`-renamed`/`-updated`, `network-forward-*`, `network-acl-*`; `instance-created`/`-deleted`/`-renamed`, `instance-updated` | as Images |
| Profiles | `profile-*`; `instance-created`/`-deleted`/`-renamed`, `instance-updated` | as Images |
| Operations | every operation event; the stream opening | as Images |
| Warnings | `warning-acknowledged`/`-reset`/`-deleted` | every 30s, stream or not: no event says one was raised |

An operation event also marks a row the moment the daemon takes the
action, whoever asked: `starting`, `stopping`, `restarting`, `restoring`,
`freezing` or `unfreezing`, until a listing taken after it ends lands.
When the stream opens, every list is fetched again for what changed while
none was; when it drops, the marks come off, the instances are listed at
once to see whether the daemon has gone, and the polls return to 10s.

While the terminal reports it isn't focused, every poll fetches at most
once a minute and the main panel's tab stops, keeping what it last drew;
the event stream refreshes the lists as ever. Focus back, every list is
fetched again and the tab starts again. A terminal that sends no focus
events is never away, and tmux passes them on only with `focus-events on`.

Only a poll catches:

- an instance's CPU, memory, processes and addresses - the 2s poll;
- an instance snapshot edited, its expiry say, which sends no event -
  the 2s poll;
- a volume's usage and an image's last use - once a minute while the
  stream is open;
- the image a rebuild run outside lazyincus pulled, and the used-by
  counts it moved - once a minute while the stream is open;
- a network's leases and state - their own tabs' tickers.

The main-panel tabs. A tab that ticks reads again on its own; one drawn
once is drawn again when a refresh changes the selected item's cache key,
which carries a fingerprint of what the tab shows - whether or not the
list has focus, so a tab being read follows too.

| Tab | Drawn | Follows a change through |
|---|---|---|
| Instance Info | every 1s | the newest instances listing |
| Instance, service, stack Logs | every 1s | its own console-log read |
| Instance Config, Env | once | the instance's config, less ic-healthd's `user.healthcheck.*` verdicts, which change every few seconds |
| Instance, service Top | every 2s | its own `ps` |
| Stack Info | every 1s | the newest stacks listing, and all but its first lines the newest services listing |
| Stack Config | once | the stack's directory and project |
| Service Info | every 1s | the newest services listing, and each instance's block the newest instances listing |
| Service Config | once | every one of its instances' config |
| Snapshot Config | once | the snapshot |
| Backup Info | once | the backup and its last `v` |
| Image Config | once | the image and what uses it |
| Volume Config | once | the volume, less its usage, which changes with every write |
| Network Leases | every 5s | its own read |
| Network State | every 2s | its own read |
| Network ACLs, Forwards | once | a `network-acl-*` or `network-forward-*` event, neither being part of the network |
| Network Config | once | the network |
| Profile Devices, Config | once | the profile |

## Stacks

One row per compose stack, a stack being a directory with a compose file
in it: the local one, and every one saved with `a`. Stacks and Services
are there whenever `incus-compose` is on `PATH` — `NewModel` asks
`exec.LookPath` once — and then Stacks is `[1]`, with the focus when a
stack is on the session's remote, and Services `[2]`. Without it neither
panel exists and the layout is what it always was. Nor do they on a
session's server that runs no OCI images (Incus 6.0 LTS, without the
`instance_oci` extension), where no stack can run; the footer says `no
OCI, no stacks` instead. A panel's `hidden` func (`composeUnavailable`)
removes them, and the layout gives a hidden panel no box.

That gate means panel numbering can't index `newPanels()` — a hidden first
panel would leave a hole at `[1]`. `visiblePanels` is what the number
keys, the title prefixes, `windowNames` and the startup focus all run over
instead; it changes only when `R` moves to a server with or without OCI.

A remote with no stack listed on it - every stack pinned elsewhere, or none
at all - keeps both panels but collapses them to their titles
(`Model.stacksHere`, set by each Stacks refresh), Stacks counting what it
lists and Services leaving out the stack (`sideTitle`). Focusing either
expands both and collapses Instances instead (`stacksCollapsed`), counting
what it lists the way Stacks does, and focus crossing that swap lands on
the panel's first main-panel tab (`stacksSwap`). Their numbers don't move:
a hidden panel would renumber everything by remote. The Stacks refresh
after startup or a remote switch (`Model.landing`) also moves the focus
from either one to Instances - or, when a popup opened first has it, the
focus the popup hands back on closing; adding or removing a stack changes
only the layout. All of it hangs on `stacksAway`, which
[`gui.collapseStacksElsewhere`](Config.md#gui) can turn off.

The local stack is the working directory's, or the one
`--project-directory` names. The flag reaches this the way `--remote`
reaches the daemon: `main` sets `INCUS_COMPOSE_PROJECT_DIRECTORY`,
validated there, and `localStackDir` reads the variable back. A working
directory with no compose file is no stack at all rather than a row saying
so — most people start lazyincus from somewhere that isn't one — but a
directory named with `-P` that has none is a row with the error. The local
stack isn't saved, so `D` and `e` refuse it. The saved ones are
`state.yml`'s ([docs/Config.md](Config.md#state)); `a` adds to it, `e`
replaces an entry in place (`ReplaceStack`), through `a`'s prompt
pre-filled and its checks, and `D` removes from it, re-reading the file
before each write so two sessions don't undo each other, and replacing it
by rename. `a` takes a path through `openTextPrompt`, a one-line prompt in
the confirmation popup (`pkg/tui/prompt.go`), and keeps it only once
`incus-compose config` has read a project out of it: `~` and a relative
path are resolved, and a path that's missing, not a directory, holds no
compose project or is already listed is refused.

A stack's config is one `incus-compose config --format json` in its
directory (`LoadComposeStack`), read in `fetchStacks`, and cached by
directory (`stackCache`): a subprocess per stack on every refresh would be
most of the cost of one. The cache forgets a stack whenever a compose verb
runs on it, so a compose file edited and then brought up shows its new
services - and after `c`, which opens the file compose-go would pick
(`ComposeFile`): the first of `compose.yaml`, `compose.yml`,
`docker-compose.yml`, `docker-compose.yaml`, in the directory or the
nearest one above with one. An override file or `-f` in the environment
isn't followed. A read that failed is tried again on each refresh — the
directory may come back — except the working directory's. `ComposeCmd` is
how every incus-compose subprocess is made: in the stack's directory, with
`INCUS_COMPOSE_PROJECT_DIRECTORY` set to it as well, since `-P` sets that
for the whole process and would otherwise point every stack at the one it
names.

The status column rolls up every compose-labelled instance in the stack's
project the way a service rolls up its replicas (`RollUpStatus`): theirs
when they agree, `partial` when they don't, `none` with nothing there,
`error` for a stack whose config couldn't be read, and - for a stack on
another remote, below - `connecting` or `unreachable`. The path column
writes home as `~`.

`followStack` is how the services panel follows the selection, the way
Snapshots follows the instances panel's. Stacks' selection calls it, and
so does every Stacks refresh, the selection being the first row until
someone moves it. It keeps the stack in `Model.selectedStack`, which
`fetchServices` reads on the loop before it asks the daemon. A different
stack — a different directory or remote, or a project the compose file now
names differently — invalidates the services `refreshSeq`, empties the
panel, retitles it and fetches for the new one. The stack is swapped
before the invalidation, and `fetchServices` takes its ticket before
reading the stack, so a fetch that isn't turned away has the new one.

Stacks refresh on the 10s cadence of the other lists that events keep
current (`slowPoll`), on any event that refreshes the instances,
and after a compose verb. While a stack pinned to another remote is listed
they stay at 10s with the stream open: that remote's events never reach
this session. The keys are the Services panel's compose verbs
with the `SERVICE` argument left off, through the same code,
parameterised by `composeTarget`. `p` pauses unless every service with
anything running is frozen. Which key runs which verb is README's
[Compose stacks](../README.md#compose-stacks) section.

Main panel tabs:

- **Info** — laid out like an instance's: the remote, project and
  directory, where the stack is listed from (at startup, saved, or both),
  and its status - or, while its remote is connecting or away, why - then
  the declared services counted by status and what's rolled up over its
  instances: health, dates, snapshots. Under headings of their own:
  **Drift** first, compose instances whose service the file no longer
  declares, declared services with none, and services with instances
  [from an older config](#changed-config); **Endpoints**, each instance's
  address and the ports its proxy devices publish (incus-compose's
  `ports:`, listening on the daemon's host, so a wildcard reads as the
  stack's remote's host - `publishHostFor` - or `*` where its URL doesn't
  give one: a unix socket, or loopback, which an SSH tunnel to the API
  is); and **Usage**, the instance counters summed, a custom volume
  shared by replicas counted once.
  Everything past the services count comes from `Model.composeState` (a
  `composeHolder`), which `fetchServices` fills for the selected stack, so
  the tab ticks until they arrive.
- **Logs** — every instance's console log, services in name order, each
  under a heading naming its replica, or its service when it has only the
  one instance. `m` jumps here, as it does on the other panels.
- **Config** — the whole of `incus-compose config`, through JSON to YAML
  for the reason the service's Config tab gives.

### Stacks on other remotes

A `remote:` ahead of the path pins a stack to that remote
(`SplitStackInput`), but only when the prefix is one of the CLI's instance
remotes, so a path with a colon in it still reads as a path. With none,
it's pinned to the session's, so a session on another remote later can't
run its verbs on the wrong daemon. It's saved as `remote:/dir`
(`ComposeStack.Ref`), its identity everywhere a directory alone was: the
same directory can be listed once per remote. `Run` pins an entry saved
before stacks had remotes to the remote it starts on (`PinStacks`), the
one each was shown against until then, which leaves the local stack, never
saved, the only one that follows the session. `listStacks` keys every
stack by the remote it's on now, so the local stack and the same directory
saved for the session's remote are one row, named by the saved entry so
`D` and `e` act on it - `D` forgetting the entry, the row staying as the
local stack, which its confirmation says. Whether a remote is the
session's is asked only where it matters (`onSessionRemote`), so starting
on another `--remote` never changes what's saved, and a remote that's
known but doesn't answer is still added: it's the remote's to fix.

`commandFor` gives a stack on another remote an `IncusCommand` of its
own (`pkg/tui/remotes.go`), through which its statuses, its services and
the Info tab's `PublishHost` go. Nothing a poll runs waits on another
server: the first ask starts connecting in the background and answers
`errConnecting`, the row reading `connecting`; a failed connect isn't
tried again for 30s; and that remote's statuses are the last ones read,
read again off to one side (`cachedStatuses`), the Stacks and Services
refreshing when a connection lands or a read changes something. The
session's own are read in the refresh, as every other list is. Services
skip a remote whose statuses last failed, the list saying so in place of
rows (the panel's `note`), and a remote gone from the CLI's
config - renamed since the stack was saved - isn't tried at all
(`unknownRemote`), its message pointing at `e`. The compose verbs and the
instances' `incus console`/`exec`/`config edit`/`file edit` need no
connection, only `INCUS_REMOTE` set to the stack's remote
(`commands.WithRemote`).

Everything else - Standalone Instances, Snapshots, Resources, the event
stream, the connection-lost modal - is the session's remote. So a stack
pinned elsewhere has instances that were never in Standalone Instances to
be filtered out, and wherever the rest of the app would vouch for the
wrong daemon - the Services and Snapshots titles, the new-snapshot prompt,
the compose and instance confirmations - `onRemote` adds "on pve01".
`space` (`stackSwitchRemote`) is `R`'s switch to the stack's remote, on a
connection its status has usually opened already: a key rather than the
selection, since a switch reloads every panel.

A remote column leads the Stacks rows whenever one is on a remote other
than the session's (`Model.stacksElsewhere`), the session's marked `*` in
green as the `R` menu marks it - the project columns' rule, a column only
where the rows would otherwise read alike. The local stack sorts first
when it's saved nowhere, then each saved remote's stacks together, each by
name: by what's saved alone, the local stack that is also a saved entry
included, since which entry that is depends on the session's remote and
switching would reshuffle the list under the cursor.

## Services

The services of the stack the Stacks panel has selected — see
[Stacks](#stacks) for when the panel is there and how it follows the
selection. With no stack, it says how to add one.

Rows come from the stack's config, not from the daemon: `parseComposeConfig`
reads `.name` and `.services`, so a service the compose file declares but
nothing is running still gets a row, in state `none`.
`GetComposeServices` then pairs each declared service with the project's
instances, matching on `user.label.incus-compose.service` via
`Instance.ComposeService()`, and records the stack's directory and remote
on each service for its Config tab and its verbs. It fetches with
`GetProjectInstances`, through the stack's remote's command
(`commandFor`), rather than reading the instances panel's list, since the
panels can be scoped anywhere, and on another remote altogether. An
instance whose label names no declared service — a one-off from
`incus-compose run` — matches no row and stays in the instances panel.

A service with more than one instance lists its replicas under it, one row
each: the panel's item is a `commands.ServiceRow`, either a service or one
of its replicas, and `ServiceRows` lays them out. This is a row type rather
than a tree — the list stays flat. `ServiceRow.SelectedInstance` is the one
answer to "which instance does this row mean": the replica, or a lone
service's only instance, and none from a service's own row, which means all
of them. That last case is what every tab, the snapshots panel and
`withServiceInstance` branch on. `ServiceRow.Instances` is the same split
for the tabs that show an instance each. Rows are rebuilt on every refresh,
so the key `refill` matches on, `ServiceRow.Key`, is what keeps the
cursor on the row it was on; without it the selection holds an index,
which by then belongs to a different replica.

`ComposeService.Status` is an instance status — the daemon's own spelling,
rendered by the instances panel's own `presentation.DisplayStatus`, a
service being the instances underneath it. Only two values are the
service's own: `partial` when replicas disagree, `none` when it has no
instances. `Health` rolls up ic-healthd's verdict on the running replicas,
worst-first.

The instances panel is the other half of the split: its filter
(`isStackInstance`) drops the instances of every service a listed stack on
the session's remote declares, whichever stack is selected, and its title
becomes "Standalone Instances" while any such stack is listed. A stack on
another remote has nothing there to drop. A compose instance no Services row
claims stays there, having no panel of its own: one of a project no stack
lists, or of a service its compose file no longer declares, which the
stack's Drift names. `C` sets `Model.showStackInstances`, which turns the
filter off and the title back to "Instances" until it's pressed again;
it's bound only when incus-compose is there to have stacks.
`Model.showProject` is computed over what's left after that filter,
not over everything the daemon returned, and again whenever the stacks
change which services they declare, or `C` is pressed. At startup and on
a change of scope the stacks are read ahead of the instances, and the two
shown together, so the instances panel doesn't show a stack's rows and then
take them away.

Because the stacks have panels of their own, startup doesn't scope the
client to one — the instances panel spans projects like every other panel,
and `P` still narrows.

Keys act on the selected row's service, passing its name as the `SERVICE`
argument every incus-compose verb takes; which key runs which verb, and
which of them a replica's row takes for itself, is README's [Compose
stacks](../README.md#compose-stacks) section, alongside the rest of what a
user sees. `composeRun` is all of them, run in the service's stack
directory (`ComposeCmd`) with `INCUS_REMOTE` naming the stack's remote,
and refreshes the instances, stacks and services panels once the
subprocess returns rather than waiting for the poll. A verb that exits
non-zero gets an Error popup, or in the [command
dock](#the-command-dock) its tab, with the error of each operation that
failed in the stack's project meanwhile, as the event stream reported it
(`failureWatch`), after a moment for one that trails the verb's exit:
with a terminal on stdout, incus-compose writes its own errors there among
its progress, out of lazyincus's reach. A stack on another remote, in a
project other than the one `P` narrowed to, or watched while the session's
stream is down, gets a stream of its own on its project for as long as the
verb runs - on another remote, if lazyincus is connected to it by then.
`logs` and `exec` are excepted, by key or typed: they can run until
interrupted, so a failure meanwhile is some other client's. A failure that
never reached the daemon - `up` waiting on ic-healthd - leaves only the
account in its dock tab, with `✗ exit N`. On the terminal it's that
account alone, unless `gui.returnImmediately` skips the prompt that keeps
it on screen: then the popup names the command and how it exited.
`s`, `d` and `f` confirm, `U` asks which kind of recreate and then confirms,
`G` its checklist and then confirms, `S`/`r`/`u`/`p`/`b`/`g` don't —
same rule as the instances panel.
The same verbs over the whole stack are the Stacks panel's. `U` can fail
on a non-local daemon for reasons that are incus-compose's, not ours — see
README's [Compose stacks](../README.md#compose-stacks).

`onServiceRow` is what splits a key between the two, a replica's row taking
the instances panel's own action where one exists. Those actions are the
instances panel's, split into handler and action for this, and they refresh
both panels (`instanceFetches`), a compose instance having a row
in each.

The keybinding menu varies with the row, which it can because it rebuilds
its bindings each time it opens. `composeRowDescription` names the other
verb where the two scopes aren't the same one, and `serviceScopedDescription`
appends "service" to the verbs only a service has — "bring up" alone, on a
replica's row, reads as bringing that replica up, which isn't a thing. The
order varies too: `serviceBindings` hands this panel's keys to
`orderByKey`, leading with the compose verbs on a service's own row and with
the instances panel's keys, in its order, on a replica's — the same keys
doing the same thing should be found in the same place. A key the order
doesn't name is listed last rather than dropped. The panels don't exist at
the first call, which is startup binding the keys rather than anyone reading
them.

The per-instance keys (`n`, `c`, `E`, `F`, `y`) reach the row's instance
through `withServiceInstance`, which acts directly on the one
`SelectedInstance` names and otherwise asks which — the reason the actions
behind them (`snapshotCreatePrompt`, `instanceCopy`) take the instance
rather than reading the selection. The menu is left for a service's own
row, that row meaning all of its replicas.

Columns work the way the instances panel's do: `serviceColumns` over
`serviceColumnRenderers` in `pkg/presentation/services.go`, taking the
instance column names rendered from the service's instances rolled up,
plus `replicas`. That one is blank unless the service has a different
number of instances from what the compose file declared —
`presentation.ServiceReplicas` is the rule, and the Info tab's line calls
it too. It counts what exists rather than what's running: the status
column says what state the instances are in and a replica's row says which
is in which, so the figure before the slash is the number of rows
underneath, and "3/4" is one replica missing rather than one stopped. A
replica's row renders the same configured columns through
`instanceColumnRenderers` instead (`replicaCell`), indented under the
service and blank where only a service has the column, so the two kinds of
row share one table. Which columns appear at all is the service half's to
decide, replica rows following it — otherwise the rows would disagree on
how many cells they have. `gui.instanceStatusStyle` covers the status
column either way; `serviceStatusStyles` supplies the glyphs for `partial`
and `none`, which no instance state has. There's no project column: every
row shares the one project, so `servicesTitle` puts it in the title
instead, followed by the stack's remote when that isn't the session's.

Main panel tabs:

- **Info** — what the compose file declares for the service, then the Info
  tab of each instance the row stands for, `presentation.InstanceInfo`
  and all, which is why this renders on a ticker. Each instance is ruled
  off by `presentation.InstanceHeading` and drops its own Name line, the
  heading having said it. The heading numbers replicas —
  "Replica 2 of 4 · web-2", the blocks
  being the same labels over and over — and numbers them over the
  service's instances rather than the ones on screen, so a replica's row
  still reads "2 of 4" while showing only itself. A service with one
  instance has no count worth printing ("Instance · redis-1"), and one
  carrying the service's own name has nothing left to say ("Instance").
  It's ruled either way: the rule is where the compose file's half ends
  and the daemon's begins, which a service with no replicas has too.
  `presentation.InstanceInfo` takes the identity lines to leave out, the
  service and the heading having just said them: where it lives, image
  and name
  always, plus health for a lone instance. The compose fields are parsed
  with the stack's config by `parseComposeConfig` and stored rendered,
  only display wanting them; the Healthcheck line is the project's, from
  `Model.composeState` (`GetComposeProject` fetches it in `fetchServices`,
  so rendering makes no API call; the tab renders off the loop, so
  it's an atomic pointer). The image is `ComposeService.ResolvedImage`, a
  running instance's reference before the compose file's, whose own value
  may carry no registry host. Each refresh builds new `ComposeService`
  values, so the instance count is part of the panel's `itemKey` —
  otherwise the ticker goes on rendering the service object the tab opened
  with. A replica's row adds its own status to that key, the way the
  instances panel does, so a restart re-reads the log.
- **Logs** — delegates to the instance logs renderer for whichever instance
  the row names; a service's own row with replicas under it stacks all of
  their logs, each under the Info tab's `presentation.InstanceHeading`.
  They stay separate streams — the buffers carry nothing to interleave
  them on — so
  `M`, `logs --follow`, is the merged view.
- **Env** and **Top** — the instance's own, through `serviceInstanceTab`:
  the row's replica answers for it, as does a lone service's only instance,
  and a service's own row with replicas under it says so instead — the same
  split the per-instance keys make through `withServiceInstance`.
- **Config** — both halves: a Compose section, the service's slice of
  `incus-compose config --format json`, read afresh in its stack's
  directory, handed to `yaml.JSONToYAML` untouched (decoding through
  `map[string]any` first would turn every count into a float64 and render
  `replicas: 2` as `2.0`), then one `presentation.InstanceConfig` dump
  per instance the row stands for, under the Info tab's own
  `presentation.InstanceHeading`.

The credits tab and the interleaved logs tab from lazydocker's Project
panel aren't ported — see [BACKLOG.md](../BACKLOG.md#3-project-panel).

### Changed config

`↻` (`C` under the `short` style) marks an instance `up` would recreate
and a service or stack with any: in Services' `update` column, and after
a stack's status. From 1.4.0, incus-compose labels each instance with its
service's config hash (`user.label.incus-compose.config-hash`);
`LoadComposeStack` asks `config --hash '*'` for the file's, cached with
the rest of the config. The comparison is incus-compose's own: an
instance created before it hashed has no label and never reads changed,
and an incus-compose without `--hash` leaves the column blank. In a
service's Info tab each instance's block has a Config line, `changed` or
`not tracked` (no label); a lone instance's change is the service's own
Changed line. What the hash covers is incus-compose's to say
([lxc/incus-compose#234](https://github.com/lxc/incus-compose/pull/234)).
A compose file edited outside lazyincus shows within two seconds, no
daemon event saying so: `statStackFiles` stats each listed stack's
compose file and `.env` (`StackFilesStamp`), and `stackCache` reloads the
one that moved.

## Instances

Lists containers and VMs across every project of the session's remote by
default, or one project when `P` scopes down - minus the instances of the
stacks listed for that remote, which the services panel holds (see
[Services](#services)). Columns mirror `incus list`'s, with health beside
status.

Rows sort by name, with stopped instances last (`sortInstances`), and the
cursor follows the selected item across a re-sort rather than holding its
index — otherwise stopping an instance moves it down the list and hands the
selection to whatever took its place.

`g` checks the OCI images instances were created from for a newer build
of the tag they were pulled by, on the session's remote and every other
one a listed stack is on and that's connected. The image gets a `↑` ahead
of its label, where a narrow panel doesn't cut it off. What runs it gets
one too: an instance, service or replica in its `update` column, after
`↻`, else in its `image` column, else by its name; a stack after its
status. A service's Info tab says it on its `Newer build` line.
Recreating with a pull, `U`, takes the new build. `G` on Stacks or
Services does it for the services of the stack you tick, in one `up`;
`--no-deps` keeps it to them, since with `--recreate` `up` would recreate
what they depend on too. Each row says from → to: the
`org.opencontainers.image.version` label, else a changed `*_VERSION`
variable, as the official images set - the one named for the image first,
any other shown by name - else the build date; `o` opens the GitHub
comparison of the two builds' revisions, or the releases, when the
image's labels name its source. An official image's source is Docker's
packaging repository, whose commits are only its Dockerfile's, so `o`
opens the release of the new version in the project it packages instead -
`redis/redis` for `redis/docker-library-redis` - or, where GitHub has no
such release or the packaging isn't on GitHub, the image's page on Docker
Hub. Reading both builds' configs costs a newer build a manifest GET or
two, which Docker Hub counts as pulls. It checks first when none of the
stack's images has been checked yet, and checks again after, for the
images the services now run - neither when [incus-beacon](#incus-beacon)
has checked every instance of the stack, whose verdicts it goes by
instead. The tag comes from the copy Incus pulled, so an image
incus-compose built has none and isn't checked, and neither is a service
with no instances yet. The check runs from this machine, not the daemon,
with the credentials in your `~/.docker/config.json`; a registry only the
daemon can reach shows its error on the Config tab. A tag that hasn't
moved costs a HEAD, which Docker Hub doesn't count against its pull
limit. `gui.checkImageUpdatesOnStart` checks at startup too. A newer tag,
`2.1` to `2.2`, isn't looked for here - see
[BACKLOG.md](../BACKLOG.md#not-lazydocker-shaped). incus-beacon finds
them, [below](#incus-beacon);
[Renovate](https://docs.renovatebot.com/modules/manager/docker-compose/)
on the compose file's repository is another way.

Which columns show, and in what order, is user-configurable via
`gui.instanceColumns`. `service`, `health` and `image` read incus-compose
config keys, so all three are blank for anything created another way.

The `image` column is that compose reference alone, having no room for
more; `Instance.Image`, which the Info tab shows, falls back to the
`image.description` the image left behind ("Alpine 3.21 arm64
(20260825_13:00)") and then to the short `volatile.base_image` fingerprint.
`presentation.GetInstanceDisplayStrings` looks up
each configured name in the `instanceColumnRenderers` map
(`pkg/presentation/instances.go`) and skips anything unrecognized, so a
new column means one entry in that map plus the default/valid-values list in
`pkg/config/app_config.go`.

Keybindings live in [README.md](../README.md#usage) — the canonical source,
keep that table current rather than duplicating it here. Three behaviors it
doesn't convey: `s`/`d` confirm before acting, `p` toggles between
`incus pause` and `incus resume` depending on current status, and `F`
can't save `/etc/hosts` or `/etc/hostname` on an OCI app container
([docs/Incus.md](Incus.md), "Files").

`U` recreates an OCI container from its image, the way `U` on Services
recreates a service: from the image it runs, as it is, or after pulling
the latest build of its tag, after a confirmation that says it can't be
undone. Config, devices and volumes stay; a running instance is stopped
and started again, and a paused one paused again after. `G` is Services'
`G` for the OCI containers no stack owns: a checklist of those with a
newer build, `g`'s or beacon's, or a newer tag
[incus-beacon](#incus-beacon) found, from → to, each recreated on a pull
of it in turn, one failing leaving the rest to go. It asks the registries
first and after as Services' `G` does, and as there not when beacon has
checked every one. Both are an Incus rebuild underneath: the
registry is read off the instance's image, or off the image keys Incus
copied onto the instance once the image has expired - then plain recreate
isn't offered - and Incus refuses an instance with snapshots, which `U`
says and `G` names in its subtitle ([docs/Incus.md](Incus.md),
"Rebuild"). An instance a Services row claims is that panel's; a compose
instance none does is Instances'.

Rename has no key and isn't on the Services panel: a compose instance's
name, `<service>-<n>`, is incus-compose's to choose. Incus renames only a
stopped instance, so a running one is stopped, renamed and started again
once confirmed. After a rename the cursor follows the instance to where
its new name sorts.

Main panel tabs, roughly what `incus info <name>` prints in one shot, split
up:

- **Info** — where the instance lives ([above](#where-an-item-lives)),
  then what it is (name, description, status, type, image, health and
  [update](#incus-beacon) where it has them, architecture, dates,
  addresses, proxy devices as ports, snapshot count),
  then the counters from `InstanceFull.State`: CPU, memory, process count,
  disk, network. A gap sets those off rather than a heading — CPU and
  memory say what they are, and a ruled heading would weigh the same as the
  replica headings stacking whole instances, a level above it. Both halves
  pad their labels to `presentation.IdentityPadding`, the tab being one
  run of them.
  Re-rendered every second (no extra API calls: the background poll already
  keeps that current). CPU is cumulative usage
  time, not a percentage — the API reports total nanoseconds since start,
  not a rate, and `incus info` shows the same.
- **Logs** — polls `Instance.TailConsoleLog()` and re-renders the
  accumulated buffer. See "Logs" below for why a raw snapshot doesn't work.
- **Config** — YAML dump of `api.InstanceFull`, nothing above it: identity
  is the Info tab's. Drawn once, and again when the config changes (see
  [What keeps them current](#what-keeps-them-current)).
- **Env** — `environment.*` entries from `ExpandedConfig` (expanded, so
  profile-inherited variables show up too).
- **Top** — process list, polled every two seconds. Incus's API reports a
  process *count* and nothing more, so this execs `ps` inside the instance
  over the client's websocket exec (no terminal needed, unlike the `E`
  shell-out). Images without a `ps` and VMs without the guest agent get the
  daemon's error instead of a list; the flag set that works is cached per
  instance, since busybox and util-linux `ps` disagree on all of them.

### incus-beacon

[incus-beacon](https://github.com/tallica/incus-beacon) checks each
instance's image on the daemon's side and writes what it found to the
instance's `user.incus-beacon.*` keys, which lazyincus reads, writing only
`user.incus-beacon.image` after a pull Incus records under another tag or
none ([docs/Incus.md](Incus.md), "Rebuild"). The Info tab says what it
found, with when that last changed - the time alone when that was today: a
newer tag on its `Newer tag` line, a newer build of the same tag on `Newer
build`, and `none` or an error on whichever beacon was asked - tags only
with `track: semver`. A newer build either of them found is what `Newer
build` says, as the column and `G` go by; otherwise `g`'s answer, when it
has one, takes the line over beacon's. The `update` column says the same
in a glyph, after `↻` and `g`'s `↑`: `↑1.31` for a newer tag, less a
variant both tags share - `1.31-alpine` over `1.18-alpine` - `↑` for a
rebuild - one `↑` when `g` found it too - red `!` for an error, `?` for
unknown, nothing when current. A verdict about a tag the instance no
longer runs - kept through a rebuild until beacon checks again - counts as
none, and one about another image, which `user.incus-beacon.image` can
name, is shown but not taken by `G`. A service's is its most telling
replica's, and a stack's row has `↑` or `!` after its status, the tag left
to the services. Beacon looks for a newer tag only with `track: semver`,
and its settings belong in the service's `labels:`, as
`incus-beacon.track: semver`, or on a profile ([its instance
keys](https://github.com/tallica/incus-beacon#instance-keys)): `u`, `U`
and `G` recreate the instance, and a key set on it goes with it. Beacon's
keys from before 0.5, `user.beacon.*`, aren't read: it moves them to the
new names on its next write.


`G` on Stacks or Services lists beacon's findings with `g`'s: a newer tag
as from → to, which on `enter` rewrites the value of the service's
`image:` line in the compose file and nothing else of it, and a rebuild
beacon saw where `g` found none; the confirmation names each move, and
isn't one `a` can skip, being an edit to the file. A service is listed
for a tag only when beacon tracked the very image and tag the file names,
so not one whose `user.incus-beacon.image` points elsewhere. An `image:`
the compose file doesn't spell out itself - a variable, an override
file's, an `extends` - keeps its line and its service as they were,
saying which; the rest go ahead. The file is replaced in one rename,
never seen half-written.

## Snapshots

Follows whichever list you're in: the instances panel's selection hands
over its instance, the services panel's whatever its row stands for — a
replica's own, and every replica's from a service's row above them, the
service's snapshots being all of theirs. Stacks hands over nothing, which
empties it. The view title names what the rows belong to, the instance or
the service - and its remote, when that isn't the session's - since the
rows alone don't say; a panel holding more than one instance's snapshots
grows a column naming the replica each came from, and groups the list by
instance before ordering it newest-first, replicas being snapshotted alike.
Each panel hands its selection over (`followSnapshotsOf`) rather than
Snapshots reading the focused view. The rows are the
`InstanceFull.Snapshots` the instance listing already carries, so moving
through a list asks the daemon for nothing; create, delete, rename and
restore re-run that listing, which is what shows their result at once, a
renamed snapshot keeping the cursor. Snapshot names can come back prefixed
with the instance (`alpine/snap0`); every other call wants the bare name,
which `snapshotName` strips.

`e` swaps the selection for every instance the instances panel holds, the
stacks' replicas included (`gui.showAllSnapshots` picks which way a
session starts). The panels go on handing their selection over while it's
on, so turning it off lands on whatever is selected by then; they just
don't rerender a list that wouldn't change. Rows group by project before
instance, and name the project with the instance once the list spans
projects, instance names being unique only within one. `n` from this panel
then snapshots the selected row's instance, not the instances panel's, and
the new snapshot is found by project, instance and name, since every
replica of a service can carry one of the same name.

`n` works from the instances panel as well as this one - it acts on what
this panel follows either way, asking which replica when that's a whole
service - and moves to the new snapshot once it exists, so taking one from
the instances panel shows you the result. It opens a two-view popup: the
editable confirmation view as a name field, and a `snapshotOptions` view
parked under it, with `tab` moving focus between them. Its own view rather
than the menu, so the menu panel's keybindings don't fight the
navigation: a second view (`snapshotOptionsView`) with bindings of its
own, drawn by `snapshotOptionsFrame` under the name field rather than
centred.

The options are fields rather than a list of actions: a row shows a value
that `← →` cycle in place, and enter means create wherever the focus is.
Modelling them as actions put a cursor on a checkbox, which reads as though
the row were a thing to run. The selected row is highlighted as a list's is
while the options have focus; its value is also bracketed, which is what
identifies the field `← →` would change when focus is in the name field and
nothing is highlighted. Hints live in the borders - a subtitle on the top,
a footer on the bottom. A popup with a subtitle widens, still centred, to
fit it beside the title (`popupColumns`): the subtitle is right-aligned on
the border the title starts, and the middle half of a narrow screen ran the
two together. Stateful is a field of its own, flipped by `← →` like the
rest, rather than another choice beside the expiries: the two are
independent, and a flat list of both reads as though picking an expiry
rules out stateful. Restore is an instance update carrying `Restore:
<name>`, not a snapshot operation.

A custom volume selected in the volumes panel is followed the same way,
its title naming the volume, and `n` there or here snapshots it. A
volume's snapshots don't come with the volume listing the way an
instance's do, so the volumes fetch asks for each custom volume's in the
same fan-out as the sizes; moving through the list still asks for
nothing. The other volume types are left alone - their snapshots are
their instance's - and selecting one leaves the panel on what it was
showing. `commands.Snapshot` is either kind, `Volume` set on a volume's,
and create, restore and delete take the volume calls for it; restore is
likewise an update of the volume carrying `Restore`. The `n` popup drops
its stateful field for a volume, which has no runtime state. The panel's
all-instances view stays instances only.

## Backups

With incus-compose, Snapshots shares its slot with **Backups**: a tab
listing the selected stack's `incus-compose backup` runs, newest first,
the way Services follows the stack. It's gone where Stacks and Services
give way to Instances (`gui.collapseStacksElsewhere`), where a stack
elsewhere's backups would sit beside this remote's snapshots; `B` on
such a stack moves the session to its remote first, as `space` does, then
opens the tab. A backup is a restore point on each of the stack's volumes
under one timestamp, which is also what names it to every backup verb.

The list is `backup list --format json`, a shell-out like the stack's
`config`; a backup's volumes and their snapshots are in the stack's
`<project>-backup` project, so the volume events are what refresh it. A
list that fails says why in place of the rows rather than as a popup on
every refresh. A stack never backed up isn't a failure: `list` answers an
empty list.

`v` runs `backup verify`, which walks every restore point, so it's asked
for rather than polled; its report stays on the row across refreshes.
`verify` exits non-zero when anything isn't `ok`, its JSON printed all
the same, so `composeStdout` keeps stdout, the JSON, apart from stderr, the
log lines that become the error. The Info tab pairs each volume with the
one holding its restore points and what `verify` said of it.

The verbs hand the terminal to incus-compose, or run in the [command
dock](#the-command-dock), the way the Services panel's do, so its own
progress and refusals are what you read:

- `n` asks for a name, which can be left empty, then whether to stop the
  stack for it. Without `--live`, `backup create` stops the services,
  snapshots their volumes and starts them again; the menu saying so is
  the confirmation. The cursor moves to the new backup: incus-compose
  picks its timestamp, so it's the newest the list didn't have before.
- `d` deletes the selected backup, `D` all but the newest N
  (`--keep-last`), confirming how many go first, counted off the list.
- `r` restores the whole stack, or one service's volumes, from a menu
  listing the services that mount a named volume - the Services panel's
  selection first. On the terminal lazyincus asks nothing: `restore` asks
  before it overwrites anything, and refuses while the services holding
  the volumes are running. In the dock nothing could answer it, so
  lazyincus asks first, naming what is overwritten, and passes `--yes`.

## Resources

Images, volumes, networks and profiles are four panels sharing one window:
a `window` on their panels puts them in the same slot, and `windows.go` is
what knows about it. The layout shows the window's active one, which is
whichever was focused there last. Their titles are the window's tab strip -
the same list on each - so the title reads as the window's rather than the
list's. When the names don't fit the title, `windowTabs` swaps in each
panel's `shortTitle` (`Images - Vol - Net - Prof`) on the layout pass, so a
resize refits them: a tab cut off the end is a list nobody knows is there.
A tab that names whose list it is - Snapshots, Backups - does so only while
on show (its panel's `plainTitle` otherwise), and the tab on show keeps its
full name longest, cut with an ellipsis before it's shortened too. Number
keys, `tab` and the side column's split all count windows, so the four take
one number and one share of the height; they read something far less often
than instances do.

`←`/`→` and `h`/`l` step list by list, lazydocker's way, so the four are
stops of their own there, where `tab` and the number keys stop at the
window; `[`/`]` stay the main panel's tabs, which Networks has five of.
The window's number key pressed again moves to its next list, and a click
on a tab's name to that one. The arrows are global bindings, and the main
panel's own - scrolling sideways - win while it has focus. It's a focus
change like any other, so a filter on one list is dropped on moving to the
next, as it is moving between any two panels. The hidden lists keep
polling, so a switch shows current rows at once.

`u` on Images, Volumes, Networks or Profiles narrows the instances panel
to what uses the item and moves there, its title naming it; `esc` there
brings the rest back and returns to the list `u` was pressed in, cursor
where it was. While narrowed it shows every user, stopped or a stack's,
the question being what uses the thing. An image's users are its `UsedBy`.
A network's or volume's `used_by` names a profile rather than the
instances that have it, so those match on each instance's expanded devices
- a NIC's `network` or `parent`, a disk's `pool` and `source` - as well as
any instance `used_by` names outright; an entry there without a project is
default's. A network or volume in a project other than default only counts
that project's instances.

`c` hands the terminal to `incus image edit`, `incus storage volume edit`
or `incus network edit` with the item's `--project` - and on the instances
and services panels to `incus config edit`, a service's own row asking
which replica the way `E` does - the way `E` hands it
to `incus exec`: the CLI opens the YAML in `$EDITOR` and re-opens it when
it doesn't validate, which a form of our own would have to reinvent per
resource. The list re-fetches when the editor exits. A host interface has
no config to edit, so `c` there says so.

## Images

Local images (`GetImages`), identified by `Image.Label()`: alias, else the
description an unaliased cached image carries (what `incus image list` shows
in its DESCRIPTION column), else the short fingerprint. It takes whatever
width the columns after it leave, down to 28 characters and cut with an
ellipsis below that - one of the `FlexColumn`s a side panel can name,
which the volumes' and snapshots' names are too, and the instances' and
services'
`image` column wherever the config puts it. With more than one they give
way in the order named, each to its own floor: the snapshots panel's
instance column goes first, repeating down a list grouped by it, before
the snapshot name you act on. `d` deletes after a confirmation. Refreshed
by the image events rather than the instance list's 2s poll: images only
change when someone pulls or deletes one, and a slower poll backs the
events up (see [docs/Incus.md](Incus.md), Events).

Each image carries the instances created from it (`Image.UsedBy`), matched
on `volatile.base_image`, and the count is the column after the label -
red at 0 - since whether an image can go is what the panel is for. The
images fetch lists instances across every project for this, whatever the
panels are scoped to: a project without `features.images` uses default's
images, so an image one project lists can be another's instances' base. A
client refused the all-projects listing falls back to its own project's;
one that can't list instances at all still gets its images, their users
`?` and none of them offered to prune. Instances are matched by
fingerprint alone, so the per-project copies incus-compose makes of an
image all count the same users. Then size, the date an instance was last
created from it, and `vm` or `cached` where they apply; the container type
every other image has isn't worth a column.

`D` prunes: a menu of the unused cached images - what Incus cached on a
launch and expires by itself - or every unused one, each with its count
and size, then a confirmation naming them all. The second is the one that
matters with incus-compose, whose copies aren't cached images and are
never expired: an old tag stays until someone deletes it. Deletes run one
at a time and a failure doesn't stop the rest; what failed is listed once
they're done.

## Volumes

Every storage pool's volumes in one list (`GetVolumes` walks
`GetStoragePools`, which brings each pool's driver too, then the volumes
of each - every project's at once while the panels span them; a pool that
errors is skipped rather than emptying the panel). Identity is
pool+type+name, since an instance and a custom volume can share a name.
Only `custom` volumes can be deleted — the rest go away with the instance or
image they belong to.

After the name come the users count - red for a custom volume nothing has
attached, the other types always belonging to something; `backup` for a
volume holding a stack's [backups](#backups), which nothing attaches
either - and the size, the two a narrow panel should keep. Sizes are a
request each (`GetStoragePoolVolumeState`), eight in flight at a time, on
every poll; where the driver can't size a volume the cell is blank (see
[docs/Incus.md](Incus.md)). Each pool's space is one more request a poll,
shown on the Config tab with the driver, and so are the users by name:
`Volume.Users` turns the used_by URLs into an instance's name, or a
profile's kind and name, with the project where it isn't the volume's.

## Networks

`GetNetworks`, managed and unmanaged alike, with the unmanaged ones - host
interfaces Incus merely reports, and only managed networks can be deleted -
filtered out until `e` shows them, the way `e` shows stopped instances
and every instance's snapshots: `e` is each list's "show what's left out".
Not `a`, which Instances spends on attach, lazydocker's key for it too.
They outnumber Incus's own networks on most hosts and have nothing to do.

The tabs are Leases, State, ACLs, Forwards and Config. Leases is a host a
row, IPv4 and IPv6 side by side, the gateway first: the daemon lists an
entry per address, which would give a dual-stack instance two half-rows.
It never wraps, whatever `wrapMainPanel` says, so a row stays one line;
IPv6, the widest, comes last, to be what a narrow panel cuts. Asking for
them takes a request per project using the network (see
[docs/Incus.md](Incus.md)). State is `incus network info`, with a bridge's
ports named by the instance and NIC on the other end. Both are ticker
tabs, leases every 5s and state every 2s: an instance starting takes a
lease without changing anything the list would notice, and no event says
it did.

ACLs is what filters the network's traffic: the ACLs `security.acls`
applies to the network, what becomes of traffic none of their rules match
(`security.acls.default.*.action`, `reject` when unset), the NICs on the
network carrying ACLs of their own - found the way `u` finds a network's
users, through each instance's expanded devices - and then every one of
those ACLs' rules, ingress and egress. Rendered once, not polled: ACLs
change when someone edits one, and a `network-acl-*` event says so -
forwards and ACLs being no part of the network, the event bumps
`Model.networkTabs`, which the cache key carries, and the tab is drawn
again.

Forwards is `incus network forward list` a port to a row: the listen
address, protocol and port, where it goes - the target port defaulting to
the listen port, as the daemon's does - and the instance holding that
address, from the instances' own addresses. A forward's `target_address`,
which takes every port no entry names, gets a row of its own. Load
balancers aren't shown; they're OVN's alone. Redrawn on a
`network-forward-*` event, the way ACLs is.

## Profiles

Every project's profiles in the all-projects view, each project having
its own `default`, so the project column is there more often than not.
After the name, how many things use it and the names of the devices it
hands out, then the description, which is the column that gives way.
Devices is the first tab, a device a row with its settings as
`key=value`: what an instance on the profile gets.

`u`, `c` and `d` are the other resources' keys. `u` matches an instance
that names the profile in its own list or is named in the profile's
`used_by`, and - as with networks and volumes - a profile in a project
other than default only reaches that project's instances. `c` is
`incus profile edit`. `d` never asks about a project's `default`, which
the daemon won't delete by name, nor about a profile in use - see
[Confirmations](#confirmations) - and only ever takes the one project's.

## Operations and warnings

Not panels: `W` opens one popup with two lists, the daemon's operations
and its warnings, `[`/`]` switching between them. Both are the remote's
rather than any item's, both are counted in the footer, and both are
looked at now and then rather than watched; as Resources tabs they cost
every other tab its name at 100 columns. The first `W` of a session opens
on the warnings if any are new, the operations otherwise, and every one
after on the list last shown.

The popup is redrawn in place as either list changes, the cursor on the
same row: an acknowledged warning moves down the list, an operation that
ends moves below the ones under way. `enter` shows all of a row, and
closing that, or answering a key's confirmation, goes back to the list.
`/` filters the list on show, keeping its order rather than ranking the
matches, and `esc` clears that before it closes the popup.
The keys are the menu item's (`menuItem.keys`), each saying whether it
changes anything, since the menu's keys mean something else in every
menu: a read-only remote refuses them here and nowhere else.

### Operations

The daemon's operations - a snapshot being taken, an image downloading,
an `incus exec` holding a websocket open - under way first, then the
session's history, newest first. The daemon forgets an operation 5s after
it ends (see [docs/Incus.md](Incus.md), "Operations"), so the history is
lazyincus's own: `operationLog` keeps what the operation events say, the
last 100 that ended, and a listing fills in what started while no stream
was open. Nothing is kept on disk, and a change of remote or project
starts it again, the history belonging to the scope the way every list
does.

A row is when it started, the status, what it does and to what, and how
long it took or how far it's got. When they don't fit, how far it's got
narrows first, to the width of the durations, so an operation under way
doesn't shift every row's columns; then the target, the project and the
description, each to a few characters on a small screen. On the first row
the cursor stays on the newest as more arrive; further down, the rows on
screen stay put. `f` steps through showing only the failed, only the
succeeded, and all of them again, for the session; the tab's title says
which. `enter` adds the error, the resources and, for a task, its metadata;
a websocket's metadata is its connection secrets, and a token - a join or
certificate token, its secret in its metadata - isn't listed at all. `d`
cancels one the daemon says may be cancelled, after a confirmation. The
footer says how many have been under way for a second or more, and in red
how many have failed since the list was last on screen. A failure followed
within a minute by the same action on the same resources going through is
greyed out as `retried` and not counted: incus-compose retries a delete the
daemon refused while ic-healthd was writing the instance's health into its
config.

### Warnings

The remote's warnings across every project and the server's own, new
ones first, the most severe first among them. A row is the severity,
`new` or `ack`, how often it's been seen, the type, the project and the
message. `a` acknowledges a new one or puts an acknowledged one back -
the daemon's own status, so `incus warning list` and every other client
agree - and `d` deletes one after asking, which the daemon undoes if the
cause persists. Its confirmation shows the whole warning: two of a type
in one project can differ only in their count and first sighting. The
footer counts the warnings no one has acknowledged.

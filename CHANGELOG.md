# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- A Remotes side panel (`0`) lists the CLI's remotes and switches as you move through it; its tabs show the server's usage, live events and storage pools.
- `→` on Remotes enters the main panel, whose arrows then walk its tabs.
- `ctrl+p` finds remotes: `enter` switches to one, `tab` lists its actions without switching.
- Compose and backup verbs run in a dock under the main panel, several at once, newest tab first; `t` focuses and enlarges it, `d` stops or closes a tab.
- `t` in the dock hides it, remembered across restarts; `t` again or a failed command brings it back.
- `T` lists the dock's commands with their status: type to filter, `enter` to go to one; `ctrl+p` finds them too.
- `r` on a finished dock tab runs its command again in the same tab, asking first.
- `y` in the dock copies the tab's whole output, uncut and without colours.
- The dock shows incus-compose's live progress, redrawn in place and in colour, with a version newer than 1.4.2.

### Changed
- The Stacks panel lists only the active remote's stacks: no remote column, no `<remote>:` before the directory in `a` and `e`, no `space` to switch.
- `u` also rebuilds the images the compose file builds (`up --detach --build`), with incus-compose 1.6 or newer; that needs buildah, podman or docker.
- Compose verbs no longer take over the terminal; `gui.commandOutput: terminal` brings that back.
- `M` follows logs in a dock tab, stopped with `d`.
- Typed `;` lines run in the dock when lazyincus knows the verb needs no terminal.
- Restoring a backup asks first in lazyincus, since there's no terminal for incus-compose's own prompt.
- On Incus 6.0, which can't run OCI images, Stacks and Services are hidden and the footer says `no OCI, no stacks`.
- Built against the Incus 7.7 client (v7.7.0).

### Fixed
- A stack whose compose file makes incus-compose log a warning, such as an unset variable, can be added and read.
- A network's Leases tab keeps each host on one line: IPv6 moves to the last column, cut at the panel's edge rather than wrapped.
- A new instance from a snapshot no longer puts the project between the instance and the snapshot in its prompt's title.
- Tab-separated columns in the main panel line up after wide characters, such as CJK or emoji.

### Security
- Built with Go 1.27.5, fixing GO-2026-7037, -7038, -7049, -7051 and -7052: excessive CPU and memory use in `net/http` and `encoding/json`, and an HTTPS proxy's connection reused for another host.

## [0.17.1] - 2026-11-14

### Fixed
- After `U` or `G` on Instances, the Images panel lists the pulled image and the new user counts at once, not at the next poll, up to a minute later.
- `U` or `G` on Instances no longer leaves incus-beacon unable to check a container whose new image a stack in its project had already pulled.

## [0.17.0] - 2026-11-14

### Added
- `U` and `G` on Instances do for an OCI container what they do on Services: recreate it, as it is or after a pull, and take a newer build or incus-beacon's tag. Incus refuses one with snapshots. Where Incus records a pull under another tag, the one asked for goes to `user.incus-beacon.image` ([demo](https://asciinema.org/a/1272436)).
- incus-beacon's verdict shows on the Info tab, in the `update` column, now on Instances too, and on the Stacks row: `↑1.31` for a newer tag, less a variant like `-alpine` both share, `!` for an error.
- `make install` builds lazyincus into `~/go/bin`.
- `U` on Stacks and Services is now a menu: recreate with the current images, or pull the latest first. Its confirmation takes `a` to stop asking, kept in `state.yml`.
- `g` on Images checks the OCI images in use for a newer build of their tag, marking them and what runs them, stacks included, with `↑`; `gui.checkImageUpdatesOnStart` checks at startup too.
- `W`'s popup filters by name with `/`, and `f` shows only the failed or succeeded operations.
- `G` on Stacks or Services lists the services with a newer image build or incus-beacon's newer tag, from → to, to tick and recreate together; `o` opens what changed. With beacon on every instance, it asks no registry ([demo](https://asciinema.org/a/1272436)).
- Stacks, services and replicas created from an older compose file are marked `↻`: what `u` recreates, from incus-compose 1.4.0 ([demo](https://asciinema.org/a/1272431)).
- The terminal's title names the remote and project, and says when the remote is read-only, so a tab shows which daemon it's on.
- `y` copies through the terminal when no clipboard command is found, as over SSH. tmux needs `set-clipboard on` to pass it on.
- On a light terminal background, the theme keys you haven't set take light defaults, and a selected row is neither bold nor brightened, which washed its colours out.
- While the terminal isn't focused, lazyincus polls once a minute and the main panel's tab stops; focus back, it catches up at once. tmux needs `focus-events on`.

### Changed
- The interface is rebuilt on Bubble Tea in place of gocui. Panels, keys and screens are as before; the next four are the differences to notice.
- In a prompt, `ctrl+y` (paste back the last deletion) and `insert` (overwrite) do nothing, and the cursor is a block rather than your terminal's own.
- With `NO_COLOR` or a terminal without colour, the selected row is shown in reverse video and the focused panel's border in bold.
- With no stack listed, focusing Stacks empties Snapshots, as focusing a stack always has, instead of keeping the last instance's.
- A list filter that matches nothing shows the list's empty message in the main panel, rather than the item selected before.
- The `oS.*Command` settings are split by shell quoting rules: a backslash inside single quotes, or before an ordinary character in double quotes, now stays.
- The selected row is a bold dark-grey bar, and the inactive selection a darker one, in place of blue and none: easier to read coloured text on.
- A selected row is bold only where its theme key lists `bold`; a config setting `inactiveSelectedLineBgColor` without it loses the bold it always had.
- With every project in view, a refresh lists the instances once instead of four times, and the 2-second poll once instead of twice.
- Internals: every panel's list now runs on one generic list, and refreshes read the daemon off the UI loop through captured sources. No change to what you see.
- Built against the Incus 7.6 client (v7.6.0).
- THIRD_PARTY_NOTICES.md in the release archives now carries the licence of every Go module the binary links.

### Fixed
- Expanding a side panel with `=` shows the rows a scrolled list had hidden above, instead of blank space below.
- Failing to reach the daemon at startup, or being refused its socket, now exits with status 1 instead of 0.
- `ctrl+c` in a shell-out no longer kills the command: a typed `; up` tears its stack down on it, as in a terminal, instead of leaving it running.
- `enter` on the main panel no longer stops `[`, `]` and the rest of its panel's keys working there.
- After a main-panel search, `[`, `]`, `E` and the other keys of the panel main was entered from work again without leaving and re-entering it.
- Moving the cursor in the main panel's search prompt no longer jumps back to the first match.
- In full-screen mode, `/` on the main panel keeps it on show while you type the search, rather than switching to the side panel.
- `/` on a list ignores case unless what you type has a capital, as the main-panel search does, and no longer matches inside colour codes.
- Top shows "Loading…" while its first process list is fetched, instead of a blank pane.
- `ctrl+p` after a main-panel search now filters the palette as you type, instead of starting from the search's text and searching the main panel.
- With `TERM=dumb`, lazyincus draws in plain text instead of quitting with "terminal not cursor addressable".
- Being killed with SIGTERM or SIGHUP, as by `make run` being stopped, now restores the terminal instead of leaving it broken.
- The "Connection lost" popup no longer comes back for a moment after the daemon answers again.
- The footer no longer counts a failure that was retried and went through, such as incus-compose's delete refused while ic-healthd updated the instance; `W` greys it out as `retried`.
- `W`'s operations lead with their start time and fit long project or resource names, which pushed the time and duration out of sight.
- An operation under way in `W` no longer shifts every row's columns as it reports its progress; on a small screen, names are cut short with `…`.
- Further down `W`'s operations, the rows on screen stay put as new ones arrive; on the first row it follows the newest.
- An operation's duration in `W`'s popup shows milliseconds under a second, where it was rounded to a tenth, often to `0s`.
- The footer counts a running operation only once it has lasted a second, so the warning count beside it no longer jumps.
- A Stacks or Services verb that fails on the daemon now shows the daemon's error in a popup once the terminal returns.
- A command typed at `:` that fails on the daemon shows its error in a popup too.
- With `gui.returnImmediately`, a compose verb or `:` line that fails says so in a popup even when nothing failed on the daemon.
- The lists keep refreshing after the screen fails to come back from a subprocess, instead of freezing for the rest of the session.
- A long line in a prompt puts the cursor where the next character goes, not at the end of the first row.
- Rows that sort equal keep the daemon's order, instead of swapping places between refreshes.
- Same-named volumes, networks or images in two projects sort by project, as instances and profiles do.
- A name with a keycap emoji such as `1️⃣` no longer shifts the columns after it one place right of the other rows'.
- Confirming a cancel or delete in `W` after `R` moved the session sends nothing, instead of sending it to the new remote.
- `P`'s menu no longer lists the old remote's projects when `R` moved the session before they arrived.

### Security
- Built with Go 1.27.4, fixing GO-2026-6809: `crypto/x509` trusted compromised intermediate certificates when verifying a server; and GO-2026-6859, a `net/http` crash.

## [0.16.1] - 2026-10-18

### Fixed
- A snapshot created with expiry "never" no longer picks up the daemon's default expiry; a new "default" choice, selected first, leaves it to the daemon.

## [0.16.0] - 2026-10-17

### Added
- `:` runs an `incus` command you type, on the focused side panel's remote and starting from its selected row's `--project` ([demo](https://asciinema.org/a/1268864)).
- `;` on Stacks or Services runs an `incus-compose` command you type in the stack's directory, on its remote.
- `tab` in the `:` and `;` prompts completes the word before the cursor: incus's verbs, flags and names from the daemon, or incus-compose's verbs and the stack's services.
- `↑`/`↓` in the `:` and `;` prompts step through the lines you've run, matching what's typed so far; saved across sessions in `history.yml`.

### Changed
- `R` keeps the project you're scoped to when the new remote has one by that name, instead of listing all its projects.

### Fixed
- On a narrow terminal, the footer's key hints stop a space short of the status beside them instead of running into it.
- On a narrow terminal, a popup's hint is cut short instead of running over its title.
- An error, or an operation's or warning's details, offers `esc/enter: close` in the footer instead of a yes or no it isn't asking.
- `W` shows how long an ended operation ran, instead of `0s` for one that reports no progress along the way, such as a command or a start.
- On a remote with no stacks, a menu opened straight after startup, `P` say, hands the focus to Instances when it closes, not back to Stacks.
- Starting, stopping, restarting, pausing or deleting a replica from Services updates its stack's status straight away, not on the next poll.
- An `oS.openCommand`, `oS.openLinkCommand` or `oS.copyToClipboardCommand` that can't be split, an unclosed quote say, is reported instead of crashing lazyincus.
- A data race between the event stream connecting and the per-project requests every listing makes is gone; the race detector found it, no symptom was ever seen.

## [0.15.0] - 2026-10-10

### Added
- `/` in the main panel searches it, highlighting the matches: `n`/`N` step through them, `esc` clears.
- `B` on the Stacks or Services panel goes straight to the stack's Backups tab, switching to the stack's remote first if it's elsewhere.
- An instance's Info tab lists its proxy devices on a Ports line, as `host:port → target`.
- An instance's Info tab shows its description, under its name.
- `F` on an instance, or a service's replica, edits a file inside it in `$EDITOR`, asking for the path ([demo](https://asciinema.org/a/1268030)).
- Rename an instance from the command palette or the `x` menu, stopping and restarting a running one once confirmed; it has no key of its own.
- Rename a snapshot the same way, an instance's or a custom volume's.
- Edit an instance's description from the command palette or the `x` menu, on Instances or a service's replica.
- Make a new instance from an instance's snapshot, from the command palette or the `x` menu on Snapshots; the cursor lands on it once it's created ([demo](https://asciinema.org/a/1268029)).

### Changed
- The `--debug` log is plain, readable lines by default; `--log-format json` keeps it JSON, one object per line.

### Fixed
- When `incus-compose config` fails, the Config tab says why instead of ending at "Error running `incus-compose config`:".

### Security
- Built with Go 1.27.2 and `golang.org/x/net` v0.60.0, fixing GO-2026-6603, -6605, -6607, -6608, -6610, -6611, -6613 and -6617 in its HTTP and TLS client.

## [0.14.0] - 2026-10-08

### Added
- `remotes.<name>.readOnly` in the config, or `--read-only` for every remote, refuses any key that would change something there; the footer says `read-only` ([demo](https://asciinema.org/a/1268023)).
- `ctrl+p` opens a command palette: every panel's actions, each naming the item it acts on, and once you type, every listed item to go to; `tab` lists an item's actions ([demo](https://asciinema.org/a/1268020)).
- `remotes.<name>.color` colours that remote's name in the footer and the borders of panels acting on it.
- Theme and remote colours also take `brightblack` to `brightwhite`, the terminal theme's bright variants.
- A Backups tab beside Snapshots lists the selected stack's `incus-compose backup` runs: `n` backs up, `r` restores, `d`/`D` delete or prune, `v` verifies ([demo](https://asciinema.org/a/1268031)).
- The Volumes panel marks the volumes holding a stack's backups as `backup` instead of an unused red `0`.
- `W` lists what the daemon is doing and did this session, with progress and errors (`d` cancels), and its warnings to acknowledge (`a`) or delete (`d`); `[`/`]` switch lists ([demo](https://asciinema.org/a/1268025)).
- The footer counts running operations, in red those that failed since you last looked, and unacknowledged warnings.

### Changed
- With the main panel or a popup focused, the list it shows keeps its selected row in bold; `theme.inactiveSelectedLineBgColor` sets the style.
- While filtering with `/`, `↑`/`↓` move through the list without leaving the filter.
- Collapsed to its title while Stacks or Services has the focus, Instances says how many it lists, as Stacks does.
- A tabbed panel too narrow for every tab's name shortens the others before the one on show.

### Fixed
- `n` on the Snapshots panel snapshots what the panel follows, asking which replica for a service, instead of the Instances panel's selection.
- A popup's title and the hint beside it no longer run together when the popup is only just wide enough for both.
- The project (`P`) and remote (`R`) menus open on the current one instead of the first, so `enter` keeps where you are.
- A text prompt's footer says `enter` submits and `esc` closes, instead of offering `y`/`n`, which type into it.

## [0.13.1] - 2026-10-03

### Fixed
- lazyincus no longer crashes at startup, leaving the terminal garbled, when stacks are listed on two or more other remotes.

## [0.13.0] - 2026-10-03

### Changed
- On a remote with no stacks, Stacks and Services collapse to their titles and the focus starts on Instances; focusing either swaps them with Instances. `gui.collapseStacksElsewhere: false` turns it off.
- Focusing Stacks empties the Snapshots panel instead of leaving the last instance's.
- At startup and after switching remote or project, each panel fills as soon as it's read, instead of every one waiting on the slowest.
- A panel not read yet says `Loading…`, in its list and the main panel, instead of looking empty.

### Fixed
- After a remote or project switch, the Snapshots panel no longer lists the snapshots of a same-named volume there, untitled.

## [0.12.0] - 2026-10-02

### Added
- A Stacks panel lists compose stacks: the working directory's, plus any added with `a` and removed with `D`, saved in `state.yml`.
- Stacks run the Services panel's compose verbs against the whole stack.
- A stack's Info tab shows its endpoints, summed usage, and drift: instances the compose file no longer declares, services never created.
- A stack's Logs tab shows every service's logs, one instance under each heading; `m` jumps to it.
- `C` on Standalone Instances shows or hides the stacks' instances, for one list of everything.
- `y` on a stack copies its project, its directory, or a published port's address.
- `M` on a stack or service follows its logs, every instance's interleaved (`incus-compose logs --follow`). It shows only new output: the Logs tabs have already read the rest.
- `e` on Stacks edits a stack's remote and directory; `c` opens its compose file in `$EDITOR`.
- `R` switches every panel to another of the incus CLI's remotes, for the session.
- `a` on Stacks takes a remote before the directory, `pve01:~/caddy`, so one list holds stacks from several servers.
- `space` on a stack switches to its remote. A remote column marks the active one `*`; titles and confirmations name any other.
- A stack whose remote is slow or away reads `connecting` or `unreachable`, and the rest of the screen carries on.
- Info tabs and Config headers start with where the item lives: remote, project, and a compose instance's stack and service.

### Changed
- A stack is saved with the remote it was added on. Ones saved earlier are pinned to the remote lazyincus next starts on: start it on your usual remote once, or `e` a stack pinned wrongly.
- The Services panel shows the selected stack's services. Stacks and Services are `1` and `2` whenever incus-compose is installed, so other panels move down two.
- Standalone Instances leaves out every listed stack's compose instances, not just the working directory's.
- Info tabs show `N/A` for usage the daemon doesn't report, instead of `(no usage reported)`.

### Removed
- `C`, the project menu on the Services panel: select the stack on the Stacks panel and press the verb's own key; `M` follows logs.

### Fixed
- A prompt's title and its hint no longer run together on a narrow terminal: the prompt widens to fit both.
- A replicated service's Logs tab leaves one blank line between replicas, not two.
- An instance whose service the compose file no longer declares shows in Standalone Instances, instead of in no list at all.
- An instance that has never run no longer shows `Last used: 1970/01/01` on its Info tab.
- `[` and `]` switch tabs again after `m` on the Services panel has jumped to Logs.
- Clicking a main-panel tab works while the main panel has focus, as it does after `m` or `enter`.

## [0.11.0] - 2026-09-28

### Added
- `--debug` logs every Incus event to `development.log`.

### Changed
- Lists follow Incus's event stream: changes made anywhere show within half a second, not on the next poll (up to 10s).
- Images, Volumes, Networks and Profiles are polled once a minute while the event stream is connected, instead of every 10s.
- Rows show `starting`, `stopping`, `restarting` or `restoring` for actions started anywhere: a shell, another client, ic-healthd.
- `p` is pause/resume, and rows show `freezing`/`unfreezing` on the way.
- The Services panel is polled every 2s with the instances, instead of every 10s.
- A VM's Info tab switches to the guest agent's view as soon as the agent starts.

### Fixed
- Config, Env, Forwards and ACLs tabs update when their item changes while open.
- "Connection lost" appears and clears within a moment, not on the next 2s check.
- A VM's Logs tab no longer repeats its log.
- Restoring a snapshot shows `restoring` on the row, and the row keeps its place.

## [0.10.1] - 2026-09-27

### Fixed
- Rows show `starting`, `stopping` or `restarting` until the action is done, and keep their place; a VM used to read `running` throughout.
- A VM's Logs tab shows its boot as clean text, without terminal codes or a grey block, each reboot on a line of its own.

## [0.10.0] - 2026-09-27

### Added
- A **Profiles** tab in Resources: each profile's users and devices; `u` lists its instances, `c` edits it, `d` deletes it.
- Custom volumes have snapshots: select one to see them in Snapshots; `n` takes one, `r` restores, `d` deletes.
- A network **Forwards** tab: each published port, where it goes, and the instance holding that address.
- A network **ACLs** tab: the ACLs applied, their default actions, NICs with ACLs of their own, and every rule.
- `c` edits the selected instance, image, volume or network in `$EDITOR`, through `incus ... edit`.
- `u` on an image, volume or network narrows Instances to what uses it; `esc` goes back.
- The Volumes list shows each volume's size and users, marking unattached custom volumes red. Sizes stay blank on a pool that doesn't report them, such as `dir` without quotas.
- The Images list shows each image's users, last use and kind; `D` prunes unused or cached images.
- Network **Leases** and **State** tabs: every lease, one host to a row, and `incus network info` with ports named by instance.
- `e` on Snapshots lists every instance's snapshots at once; `gui.showAllSnapshots` starts that way.
- `S` on a service with stopped dependencies offers to start them too (`start --with-deps`).

### Changed
- Stop, delete and restore prompts name the item's project when the list spans several; deleting something in use says so instead of asking.
- `y` opens a copy menu on every list - an instance's name or addresses, an image's fingerprint, and so on; `y y` copies the name.
- `←`/`→` and `h`/`l` move between lists, as in lazydocker; `tab`/`shift+tab` move a panel at a time.
- Long names use the room a wider panel gives them instead of a fixed cut.
- The Networks list hides the host's unmanaged interfaces; `e` shows them.
- Images, Volumes and Networks share one **Resources** panel, `3` (`4` with Services); `3` again switches tabs. `4`–`6` no longer reach those lists.
- Built against the Incus 7.5 client (v7.5.1).
- A release is published only once its commit passes the tests, lint and govulncheck.

### Security
- `golang.org/x/crypto` v0.57.0, fixing GO-2026-6354 and GO-2026-6355 (neither reachable from lazyincus); dependencies are checked weekly and kept current by Dependabot.

## [0.9.1] - 2026-09-26

### Fixed
- A paused or stopped instance no longer shows the health it had while it ran. The health column is ic-healthd's verdict, which it rewrites on its own schedule: seconds after a pause or stop, and never while ic-healthd itself is down, so a frozen replica read `healthy` in the meantime - and could make its service read healthy too. Health is shown for running instances only; the status column already says why a stopped one has none.
- Stopping or restarting one replica of a compose service no longer fails when it's slow to shut down. A replica's row asked Incus for a clean stop and gave up when that timed out, reporting `Failed shutting down instance` and leaving the replica running. Its keys now do what incus-compose does to each of its own instances: a stop gets ten seconds and is then forced, a restart is that stop followed by a start, and a stopped, killed or paused replica is marked as deliberately down, so ic-healthd's restart policy leaves it alone rather than bringing it back. Starting or unpausing it clears the mark.

## [0.9.0] - 2026-09-25

### Added
- `=` expands the focused side panel and collapses it back, so the space the side column gives each list is now a decision you make while reading rather than one you commit to in the config file. `gui.expandFocusedSidePanel` still says which way a session starts, and `=` owns it from then on — a config reload won't pull it back.
- Releases carry prebuilt binaries for macOS and Linux, on both amd64 and arm64, so installing no longer means having a Go toolchain and building from source, and a `checksums.txt` to verify the archive you downloaded against. v0.8.1 got its set after it was published; from this release on, every tag builds and publishes them.
- lazyincus installs with Homebrew on macOS — `brew install tallica/tap/lazyincus` pours the release binary.

### Changed
- lazyincus asks the daemon for every instance's details in one request every two seconds, the way `incus list` does, instead of one request per instance every second - a dozen instances used to be a dozen requests a second while you did nothing. Type, addresses and snapshot counts are there as soon as the list appears, rather than filling in a moment later, and the snapshots panel keeps up with the same two-second poll: a snapshot taken, deleted or expired outside lazyincus shows within two seconds rather than ten.
- The Config tab lists every level of what it shows in the order Incus itself does, the way `incus config show` prints it. Only the top level kept that order before; everything nested under it - an instance's state, its network counters, a snapshot - came out alphabetical, which put `swap_usage` ahead of `usage` and split related fields apart.

### Removed
- The Donate link is gone from the footer. It crowded the key hints - on a narrow terminal it cut them off mid-word - and it only opened Incus's GitHub page. The README already says how to back the people lazyincus is built on, under [Supporting upstream](README.md#supporting-upstream), and how to help with lazyincus itself, under [Contributing](README.md#contributing).

### Fixed
- Nothing in a list goes blank when its row is selected. With the default blue selection, anything drawn in blue vanished under the cursor: a snapshot's expiry date, an instance or service's image, an `unmanaged` network, and the in-between statuses such as `starting` and `stopping`. The expiry is magenta now, the in-between statuses yellow like `frozen`, and the image and `unmanaged` plain.
- Switching project clears the snapshots panel. It used to go back to showing the snapshots of whatever instance you'd selected in the project you left, where `d` and `r` would act on them.
- A confirmation or error whose message wraps no longer loses its last line. The popup was sized by counting the message's characters, but the text wraps at word boundaries and can need more rows than that count, and the count took an error's colour codes for text as well.
- A row cut to fit its panel no longer splits an emoji sequence in two. The cut counted each emoji joined into a sequence - a family, say - as a wide character of its own, so it came early and could land inside the sequence, leaving half of it and a stray joiner before the ellipsis.
- Pasting into a list no longer types the pasted text as keypresses. Pasting `mosq` over the instances list used to open the Logs tab, open the config file, ask to stop the instance and quit, one letter each; the paste is now ignored there, and in the filter (`/`) it arrives as text.
- Moving through the instances or services list no longer waits on the daemon. Every cursor move used to fetch the selected instance's snapshots before drawing, one request per replica, which on a remote daemon made each keypress as slow as the round trip. The snapshots come with the instance listing now. Opening the project menu (`P`) and switching project no longer freeze the screen either; the status line says it's loading.
- In the all-projects view, moving straight from one item to another of the same name in a different project shows the second one's details. The main panel took the two for the same item and kept showing the first's.
- A row too wide for its panel now ends in an ellipsis instead of being cut off without a word. gocui draws a long row up to the view's edge and stops, so a clipped `192.0.2.144` read as a short address rather than a hidden one — the kind of thing you copy before noticing. Every side panel and menu marks the cut, and re-cuts as it happens when the width changes, by `+` or by resizing the terminal. A row that only runs long on blank padding is left unmarked, having nothing hidden.

### Security
- The `--debug` log, `development.log` in the config directory, is created readable by you alone. It records the commands lazyincus runs and the errors they come back with, and was created readable by every user on the machine. A log that already exists keeps its permissions - `chmod 600` it, or delete it and let the next `--debug` run start a new one.

## [0.8.1] - 2026-09-20

### Changed
- The Snapshots panel on a replicated service's own row now lists every replica's snapshots, instead of standing empty because no single instance was selected. The rows group by replica and grow a column naming it, the panel's title carrying the service's name; a replica's own row still shows that replica alone. Taking a snapshot (`n`) from a service's row still picks a replica first, and the panel drops to that one instance so the new snapshot is unambiguous. `d`'s confirmation now names the instance along with the snapshot, replicas being snapshotted under the same names.

## [0.8.0] - 2026-09-20

### Added
- `--remote <name>` (`-r`) picks the daemon for the session, an alternative to `INCUS_REMOTE=<name> lazyincus` and to changing the CLI's default. The flag sets that same variable at startup, so `incus console`, `incus exec` and every incus-compose verb — subprocesses that read the environment themselves — land on the daemon the panels are showing. See [docs/Remotes.md](docs/Remotes.md).
- `--project-directory <dir>` (`-P`) points the Services panel at a compose file somewhere other than the working directory, an alternative to `INCUS_COMPOSE_PROJECT_DIRECTORY`, whose name it borrows and whose variable it sets. A path that isn't a directory is refused at startup rather than showing up as a missing panel.

### Changed
- The Logs tab on a replicated service's own row now shows every replica's log, one after another under the same heading the Info and Config tabs use, instead of a message saying to pick a replica. The streams stay separate rather than interleaved — the console buffers carry nothing to order them by — so `C`'s `logs --follow` is still the merged view of the stack.
- `S`, `s`, `r`, `p`, `d` and `f` act on the selected replica rather than on its whole service: a replica's row is an instance, and these are the instances panel's own keys, so `s` stops that one container and `d` deletes it (incus-compose creates it again on the next `u`). `u`, `U`, `b`, `g` and `C` have no per-replica form and still act on the service, from any of its rows. `x` reads the row under the cursor: `d` reads "bring down" on a service and "delete" on a replica, and the verbs only a service has say so there — "bring up service", not "bring up", which at the top of a replica's menu read as bringing that one replica up. The menu's order follows the row as well: a service's own row leads with the compose verbs as before, a replica's with the instances panel's keys in the instances panel's order.
- A service with replicas now lists them under it in the Services panel, one indented row each, rendered in the same columns as the service. Selecting a replica points everything that needs a single instance at it: the Logs, Env and Top tabs show that replica's rather than a message, Info and Config show that replica alone, the snapshots panel follows it, and `n`, `E` and `y` act on it without first asking which. The service's own row above them means all of its replicas, which is what selecting the service has always meant — every tab reads there exactly as it did before. The compose verbs still act on the whole service from any of its rows, compose having no per-replica form of them.
- Info and Config rule their sections off with the heading inside the rule, rather than printing it as a bare line. Every instance block opens with one, so the rule is reliably where the compose file's half of the tab ends and the daemon's begins. Replicas are numbered — "Replica 2 of 4 · web-2", the blocks being the same labels over and over — and numbered over the service's instances rather than the ones on screen, so a replica's own row reads "2 of 4" while showing only itself. A service with a single instance is headed "Instance · redis-1", no count being worth printing, or just "Instance" where the instance carries the service's own name.
- The Info tab's **Stats** heading is gone, a gap setting the counters off instead: CPU and memory say what they are, and a heading there weighed the same as the ones dividing whole instances, which are a level above it. The counters now line their values up with the identity lines above them, the two halves having run together.
- The Services panel's `ipv4`/`ipv6` columns are blank on a service with replicas: each replica's row carries its own address, and four sets of them side by side pushed the columns after them off the panel.
- The `replicas` column is in the Services panel's default columns, now that a missing replica is a missing row and the figure before the slash is the number of rows underneath. It counts what exists against what the compose file declared, not what's running: the status column says what state the instances are in, and each replica's row says which is in which, so "3/4" means one replica missing rather than one stopped. It stays blank for every service that has what the file asked for, which is every unreplicated one.
- `C` on the Services panel is now the project's actions rather than a list of every verb twice: the same verbs the service keys run, with the `SERVICE` argument left off. It takes no selection, so a stack whose services have never been deployed can be brought up from an all-`none` panel. The verbs it used to hold for the selected service get keys of their own — `p` pauses, or unpauses an already-frozen service, the way the instances panel's `p` toggles freeze; `f` kills (after a confirmation), `b` builds, `g` pulls. The menu lists the same verbs in the same order, pause among them as the one row the key is, plus `logs --follow` for the whole stack.

### Fixed
- A state change or a delete is retried for a few seconds while the daemon reports the instance busy with another operation, instead of failing outright. A compose stack with healthchecks has ic-healthd stamping a verdict into every instance's config on a timer, and a key pressed as one of those landed came back with `Instance is busy running a "update" operation` — most visibly on the force-stop-then-delete path, where the delete follows the stop with nothing in between.
- `a` on an OCI application container now says why instead of failing: those run the image's entrypoint rather than an init system, so there is no console device and `incus console` comes back with "operation not supported by device". The message points at the Logs tab, which is where that output goes, and at `E`, which still works. The Services panel drops `a` altogether, a compose service being an OCI image as a rule.
- Popups no longer grow past the edges of a short terminal. A popup is sized to its content, and one taller than the screen ran off both ends of it rather than scrolling — the keybinding menu (`x`) on anything under about 30 rows. It's now capped to what the screen holds, which is what lets it scroll.

## [0.7.0] - 2026-09-19

### Added
- **Services** side panel, for [incus-compose](https://github.com/lxc/incus-compose) stacks. It appears only when a compose file is in the working directory, and then it's panel `1` — one row per service that file declares, with everything else shifting down a number. Because the rows come from the compose file rather than the daemon, a service that's declared but not running still gets one, in state `none`; the title names the compose project, every row sharing it. Tabs: Info (what the compose file declares for the service — image, command, restart policy, ports, volumes, devices, depends-on — then each of its instances' own Info tab), Logs, Config (the service's slice of `incus-compose config`, then the daemon's own dump for each instance), Env and Top. Logs, Env and Top show the service's one instance, and say so when it has replicas. See [docs/Panels.md](docs/Panels.md#services).
- `u`/`U`/`S`/`s`/`r`/`d` on the Services panel run `incus-compose up`/`up --pull always --recreate`/`start`/`stop`/`restart`/`down` for the selected service, confirmed the way the instances panel's own keys are, and named the way its keys are: bring up, pull & recreate, start, stop, restart, bring down. `C` opens the verbs without a key of their own — `kill`, `pause`, `unpause`, `build`, `pull`, `logs --follow` — each listed for the service and for the whole project.
- `m`/`n`/`a`/`E`/`y` work on the Services panel too, acting on the service's instance and asking which one when it has replicas.
- `gui.serviceColumns` reorders or hides the Services panel's columns, the way `gui.instanceColumns` does for the instances panel and over the same column names, rendered from the service's instances rolled up — plus `replicas`, which is off by default: it's blank unless what's running differs from what the compose file declared.
- `health` and `image` columns in the instances panel, read from incus-compose's config keys and blank for anything created another way. `health` is in the default column set, beside status on both panels; `image` is not. See [docs/Config.md](docs/Config.md).
- README has a [Compose stacks](README.md#compose-stacks) section: what the panel needs, what each key runs, and the columns that read a stack straight from the daemon with no compose file in sight.

### Changed
- The instances panel's **Stats** tab is now **Info**: what the instance is — name, status, type, project, the image it was created from, architecture, created and last-used dates, addresses, snapshot count, and its health where it has one — then those counters under a Stats heading. The Config tab is the YAML dump alone, that identity having moved.
- The snapshots panel follows the Services panel the way it follows the instances panel: the selected service's instance, and none at all while it has replicas.
- `gui.instanceStatusStyle` covers the Services panel's status too, that status being an instance's: a frozen service reads `frozen`, not `stopped`. Only `partial` (replicas disagreeing) and `none` (no instances) are the service's own, with glyphs of their own.
- `ipv6` is no longer one of the instances panel's default columns; `gui.instanceColumns` puts it back.
- The instances panel is titled **Standalone Instances** and leaves out the local stack's instances whenever the Services panel is holding them, mirroring lazydocker. Another project's compose instances stay put — they have no panel of their own.
- Starting lazyincus from a directory with a compose file no longer scopes every panel to that project. The stack has its own panel now, so the instances panel spans projects like the rest; `P` still narrows.

## [0.6.1] - 2026-09-13

### Fixed
- Losing the connection to the daemon crashed the app. It now says so in a modal and keeps polling, closing the modal once the daemon answers again; `esc` dismisses it in the meantime. Nothing reconnects — the client dials per request — so recovery is just the poll getting through.
- No failed action can end the app any more. An error out of a keybinding or a background refresh went straight to gocui's main loop, which exits on it; anything that isn't the daemon being unreachable now opens the usual error panel.
- Requests wait five seconds on the dial, and the connect at startup ten, rather than however long the OS takes to give up on a host that has gone away — which froze the panel for a minute or more. Only the connection is capped; transfers take as long as they take.
- Failing to connect at startup prints the remote and what went wrong with it, instead of a stack trace.

### Added
- [docs/Remotes.md](docs/Remotes.md): connecting to a daemon that isn't the local one — picking a remote with `INCUS_REMOTE`, adding one with a trust token, reaching one over an SSH tunnel, and the three things that go wrong when incusd runs in a local VM. macOS Local Network Privacy and guest clock skew both fail with errors that accuse the wrong component. `scripts/check-local-network.sh` tells the first one apart from a genuinely unreachable host.

## [0.6.0] - 2026-09-12

### Fixed
- A popup could be left stranded on screen: pressing a panel key while a confirmation was open moved focus behind it, with no way back into the dialog. Focus landing outside a prompt now takes the prompt down with it.
- Text typed into a prompt stuck around for the next one, so naming two snapshots in a row produced the two names concatenated. An editable view keeps its contents in a text area that outlives the popup.

### Added
- `n` takes a snapshot from the instances panel as well as the snapshots one, and lands you on the new snapshot afterwards.
- Snapshots can now carry an expiry (after which Incus deletes them) and include the instance's running state. `n` opens a name field with an options box under it — `tab` moves between them, `← →` change the focused field's value, and `enter` or `ctrl+s` creates from either box. Both fields default to off, so name-and-enter is the plain snapshot it always was. Snapshots that expire say so in the panel. Space activates a menu row too, which the binding carried since the port had never actually done.

## [0.5.0] - 2026-09-12

### Added
- All projects are now listed at once, and that's the default: instances, images, volumes and networks from every project, with `P` to scope down to a single one. Actions run against the project the item came from rather than whichever one the client is scoped to, so starting, deleting or snapshotting an instance from another project works from the aggregate view. A project column appears only on panels whose contents actually span projects, so a server with one project looks exactly as it did.
- Optional `service` column for the instances panel, showing the [incus-compose](https://github.com/lxc/incus-compose) service an instance came from (`user.label.incus-compose.service`). Off by default — add it to `gui.instanceColumns` — and blank for instances created any other way.
- `a` attaches to the selected instance's console, shelling out to `incus console` the way `E` does for exec. Detaching is Incus's own ctrl+a q, which it prints on connect.

### Fixed
- The keybinding menu showed nothing for `tab` and a stray `Ė` for `shift+tab`: unnamed keys are rendered by formatting their key code as a character, and those two had no name. They now read `tab` and `shift+tab`.
- The message shown when exec'ing into an instance said to press ctrl-p then ctrl-q to detach — Docker's sequence, carried over by the port. Incus's exec ends when the shell exits, which is what it says now.

## [0.4.0] - 2026-09-12

### Added
- `tab` and `shift+tab` cycle through the side panels, wrapping at both ends, as an alternative to the number keys.
- `gui.expandFocusedSidePanel` gives the focused side panel the space the others aren't using, collapsing them to their title and first row — worth turning on now that there are five panels sharing the side column. Off by default; falls back to an even split on a terminal too short to fit them all collapsed.
- Snapshots panel, showing the selected instance's snapshots and following that selection: `n` takes a new one, `r` restores, `d` deletes, each with a confirmation. This replaces the read-only Snapshots tab in the main panel, which showed the same table with nothing to do to it.
- Images, Volumes and Networks panels, alongside Instances: `1`-`5` switch between them, `d` deletes the selected item after a confirmation, and the main panel shows its details. Side panels split the side column evenly. Only custom volumes and managed networks can be deleted — the rest belong to an instance or to the host, and say so rather than letting the daemon reject the attempt.
- Main panel Top tab: the processes running inside the selected instance, refreshed every two seconds. Incus's API only reports a process count, so this execs `ps` in the instance over the client's websocket exec — instances whose image has no `ps` (many OCI images), and VMs without the Incus guest agent, show the daemon's error instead of a list.

### Changed
- Instances now sort by name, with stopped ones last. Previously each status had its own rank, so a frozen instance sorted between running and stopped ones and the list reshuffled more than it needed to.

### Fixed
- Focusing a panel with nothing in it left the previous panel's content in the main panel: the "no items" message was built as a task and never queued. Most visible on the snapshots panel, which is empty for any instance that has none.
- Stopping an instance moved it down the list and left the selection on whatever row it had occupied, so a different instance silently became selected. The cursor now follows the selected instance across a re-sort.

## [0.3.0] - 2026-09-12

### Added
- Project awareness: `P` opens a menu of the server's Incus projects and re-scopes the instance list to the one picked, and the footer now shows which project it's scoped to alongside the remote (e.g. `Incus v6.11 (colima/default) ●`). Instances in any other project were previously invisible — including every `incus-compose` stack, since incus-compose gives each compose project an Incus project of its own.
- `o` opens the lazyincus config file with the configured open command, and `O` opens it in `$VISUAL`/`$EDITOR`. Both are global keybindings.
- [docs/Port.md](docs/Port.md): the lazydocker rename map and package layout, moved out of CLAUDE.md.
- Config changes now take effect without restarting lazyincus — an edit made with `O` as soon as the editor exits, any other edit within ~2s. `gui.screenMode` and `gui.language` still need a restart; see [docs/Config.md](docs/Config.md#reloading).

### Fixed
- `m` opened the Stats tab, not Logs, despite being bound as "view logs" everywhere it's described. It selected main-panel tab 0, which stopped meaning Logs when the Stats tab was added ahead of it. Tabs are now selected by key.
- `gui.screenMode: "full"` silently did nothing: the docs and `config.example.yml` documented `full` while the code only matched `fullscreen`, so `full` fell through to the default. Both spellings are now accepted.

### Changed
- Trimmed the verbose comments carried over from the initial port — the console-log drain-on-read behavior alone was explained in three doc comments plus CLAUDE.md. Code comments now carry what the code can't say; the background lives in CLAUDE.md.
- `docs/Config.md` and `config.example.yml` described `ignore` as matching instance names; it matches any displayed column, status and IP addresses included.
- CLAUDE.md cut from 381 to ~180 lines: the "intentionally dropped" list and the unverified-VM questions now live only in BACKLOG.md (where the work items already were), the rename map and package layout moved to docs/Port.md, and resolved open questions were dropped in favour of the changelog entries that already describe them.

## [0.2.0] - 2026-08-25

### Added
- Deleting a running instance now offers to stop it first and retry, instead of just surfacing Incus's refusal. Mirrors `incus delete --force`: stops without waiting for a clean shutdown, then deletes (skipping the delete for ephemeral instances, which Incus discards on stop).
- Instances panel: `y` copies the selected instance's IPv4 address to the system clipboard (the first address, if it has several). The clipboard tool is auto-detected from `pbcopy`/`wl-copy`/`xclip`/`xsel`, and can be overridden with the new `oS.copyToClipboardCommand` config option.

## [0.1.0] - 2026-08-22

### Added
- Initial MVP port of [lazydocker](https://github.com/jesseduffield/lazydocker) targeting [Incus](https://linuxcontainers.org/incus/) instead of Docker.
- Instances panel: list containers and VMs, start/stop/restart, pause/unfreeze, delete, view console logs, exec a shell into an instance.
- Main panel Logs and Config tabs for the selected instance.
- Main panel Stats tab: CPU (cumulative usage time), memory, process count, per-disk, and per-interface network usage (type, state, host-side veth, MAC, MTU, traffic counters, assigned IP addresses) for the selected instance, read from data the background instance-detail refresh already fetches.
- Main panel Snapshots tab: read-only table of an instance's snapshots (name, taken-at, expires-at, stateful), matching `incus info`'s own Snapshots table.
- YAML user config at `~/.config/lazyincus/config.yml`.
- English-only i18n.
- `LICENSE` (MIT, retaining lazydocker's original copyright as required for this derivative work) and `THIRD_PARTY_NOTICES.md` (gocui, BSD; Incus client, Apache-2.0).
- `.gitignore` for build output and logs.
- `.golangci.yml` lint config, adapted from lazydocker's linter set and migrated to golangci-lint v2's config schema.
- `docs/Config.md` documenting lazyincus's actual (smaller) config schema.
- `config.example.yml`, a fully commented copy of the config defaults to copy from.
- Daemon connection uses Incus's own remote-resolution logic (`shared/cliconfig`, the same mechanism the `incus` CLI uses) rather than a bare local-unix-socket connect, so it works on non-Linux daemon setups (e.g. `colima start --runtime incus`) where the socket lives at a path recorded in the user's `~/.config/incus/config.yml` remote config instead of a standard Linux location.
- Footer now shows the connected Incus daemon version, remote name, and a live connection indicator (e.g. `Incus v6.11 (colima) ●`), updated from the existing background instance-list poll.
- `Makefile` with `run`, `build`, `test`, `vet`, `lint`, `clean` targets.
- Instances panel's Type column now distinguishes OCI-based application containers from plain containers (`container (app)` vs `container`), matching `incus list`'s TYPE column (checks the `volatile.container.oci` expanded-config key). Populates once background instance-detail refresh has run, same as the IP column.
- Instances panel now shows a snapshot count column, matching `incus list`'s SNAPSHOTS column.
- Main panel Env tab: `KEY=value` list of the instance's environment variables, read from `InstanceFull.ExpandedConfig`'s `environment.*` keys (so profile-inherited variables show up too).

### Changed
- Instances panel's IP addresses column now separates multiple addresses with a space instead of a comma, closer to `incus list`'s layout.
- Instances panel now shows name first and status second, instead of status first.
- Instances panel's status column is now lowercased (e.g. `running` instead of `Running`).
- Instances panel's columns (which ones are shown, and in what order) are now configurable via `gui.instanceColumns` (`name`, `status`, `type`, `ipv4`, `ipv6`, `snapshots`). The IP addresses column is now two separate columns, `ipv4` and `ipv6`, instead of one mixed column.
- On macOS, the config file is now read from `~/.config/lazyincus/config.yml` if that directory already exists, before falling back to the previous default of `~/Library/Application Support/lazyincus/config.yml`.

### Fixed
- Footer connection indicator wasn't updating after startup — it was only rendered once (`setInitialViewContent`), so `IsConnected()` changes (e.g. stopping the Incus daemon) never reached the screen. Now redrawn on every background poll tick alongside the instance list refresh.
- Logs tab would show real output right after selecting an instance, then flicker to "Nothing to display" on the next poll tick. Root cause: Incus's console log endpoint drains newly-buffered bytes on each read rather than returning the full accumulated content, so a "replace the display with the latest raw snapshot" polling loop only ever showed whatever arrived in the last second. `Instance.TailConsoleLog()` now accumulates successive reads into a capped per-instance buffer instead. (This also corrects the earlier "Verified" note below, which misdiagnosed empty logs as containers not writing to their console.)
- Logs tab would flood with the same messages repeated every second once an instance was stopped. The drain-on-read behavior `TailConsoleLog` relies on only holds while an instance is running and writing to the live console ring buffer - once stopped, incusd instead serves the same persisted log file on every request, so the accumulate-on-every-fetch logic kept re-appending the whole log every poll tick. `TailConsoleLog` now checks the instance's running state and only fetches once after it stops, leaving the buffer untouched until it starts running again.
- `config.example.yml`'s `oS.openCommand`/`openLinkCommand` were shown set to literal empty strings; copying the file verbatim would have silently overridden the platform-computed default (e.g. macOS's `open {{filename}}`) with an empty command, breaking file/link opening. Both are now commented out with an explanation instead.

### Verified
- Tested end-to-end against a live Incus daemon (via colima): Instances panel lists real instances with live status/IP, navigation and tab switching work, Config tab renders full instance details correctly.

### Known limitations
- Images, Networks, Volumes, Services/Project panels, custom/bulk commands, the Top tab (per-instance process list) and historical usage graphing, non-English translations, and Windows support are not yet implemented — see [BACKLOG.md](BACKLOG.md).
- VM instances are untested beyond basic listing/start/stop/delete: freeze/unfreeze, exec, and delete-while-running haven't been verified against a real VM (only containers so far) — see [BACKLOG.md](BACKLOG.md).

[Unreleased]: https://github.com/tallica/lazyincus/compare/v0.17.1...HEAD
[0.17.1]: https://github.com/tallica/lazyincus/compare/v0.17.0...v0.17.1
[0.17.0]: https://github.com/tallica/lazyincus/compare/v0.16.1...v0.17.0
[0.16.1]: https://github.com/tallica/lazyincus/compare/v0.16.0...v0.16.1
[0.16.0]: https://github.com/tallica/lazyincus/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/tallica/lazyincus/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/tallica/lazyincus/compare/v0.13.1...v0.14.0
[0.13.1]: https://github.com/tallica/lazyincus/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/tallica/lazyincus/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/tallica/lazyincus/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/tallica/lazyincus/compare/v0.10.1...v0.11.0
[0.10.1]: https://github.com/tallica/lazyincus/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/tallica/lazyincus/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/tallica/lazyincus/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/tallica/lazyincus/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/tallica/lazyincus/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/tallica/lazyincus/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/tallica/lazyincus/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/tallica/lazyincus/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/tallica/lazyincus/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/tallica/lazyincus/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/tallica/lazyincus/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/tallica/lazyincus/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/tallica/lazyincus/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/tallica/lazyincus/releases/tag/v0.1.0

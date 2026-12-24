# Launch

## Purpose

Open the originating agent's repository in a dedicated Zed review instance.

## Global Constraints

- Relais runs on macOS and requires Rex, Git, and Zed. The review workflow has
  been exercised with Zed 1.33.0.
- The Rex action defaults to `cmd+shift+r` and accepts `opts.key`.
- The recognized agent names are `claude`, `codex`, `opencode`, and `pi`.
- Each origin pane can have one running review.

## Requirements

### Open the originating repository

The Rex action SHALL open the root of the focused agent's Git repository in a
dedicated Zed instance and bind the review to the Rex session, pane, and process
captured at launch.

#### Open a review from a supported agent

- **WHEN** the user invokes the action from a pane running a supported agent
  inside a Git working tree
- **THEN** Zed opens the Git root in a review bound to that pane and process

#### Reject an invalid origin

- **WHEN** the action has no focused terminal, cannot read its foreground
  process, finds an unsupported agent, or cannot determine the Git root
- **THEN** Rex reports an error and no review opens

#### Reject a duplicate review

- **WHEN** a review is already running for the same pane
- **THEN** Rex reports that the review is already open

#### Review from two different panes

- **WHEN** the user opens a review from each of two supported Rex panes
- **THEN** each review opens in a separate Zed instance with its own origin

### Isolate the review profile

The review SHALL use a temporary profile with copies of personal settings,
keymaps, installed extensions, and the extension index. It SHALL share the work
directory when one exists.

#### Open a review alongside the regular editor

- **WHEN** a review opens while ordinary Zed is running
- **THEN** the review has its own profile, Relais agent, and review keybindings
- **AND** downloaded language servers in the shared extension work directory are
  available to both instances

#### Open without fullscreen permissions

- **WHEN** macOS prevents fullscreen automation
- **THEN** the review remains available in a regular Zed window
- **AND** Rex reports the missing permission when the launcher identifies it

### End the review with its window

The review SHALL release its temporary profile when its Zed process exits.

#### Close the last review window

- **WHEN** the user closes the last window of a review instance
- **THEN** that process exits and its temporary profile is removed
- **AND** the shared extension work directory remains available

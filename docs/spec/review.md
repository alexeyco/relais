# Review conversation

## Purpose

Collect code selections and review comments in Zed and exchange messages with
the originating agent.

## Global Constraints

- `cmd+alt+n` creates a Relais thread in the review window.
- `cmd+>` adds a selection to the active thread's draft.
- Each review accepts one active request across its threads.
- A request has 15 minutes to wait for the originating agent and receive its
  answer.

The flow starts when the reviewer sends a draft.

```mermaid
sequenceDiagram
  participant Zed
  participant Relais
  participant Rex
  participant Agent
  Zed->>Relais: Submit draft
  Relais->>Rex: Deliver request to the origin pane
  Rex->>Agent: Submit request
  Agent-->>Relais: Return answer
  Relais-->>Zed: Display answer in the thread
```

## Requirements

### Collect selections in the active draft

The review SHALL allow a reviewer to collect multiple selections and comments in
one active Relais draft.

#### Compose one request from multiple files

- **WHEN** the reviewer opens a Relais thread with `cmd+alt+n`, adds selections
  from multiple files with `cmd+>`, and writes comments in the draft
- **THEN** the draft retains the selections and comments in order
- **AND** sending the draft delivers them as one request

### Route to the captured origin

Relais SHALL target the captured Rex session and pane. It SHALL verify the
captured foreground PID before each input event.

#### Focus a different pane

- **WHEN** the reviewer changes Rex focus after opening a review and sends a
  draft in Zed
- **THEN** the original pane receives the request

#### The originating agent is busy

- **WHEN** the original agent is busy when a draft is sent
- **THEN** Relais waits within the request deadline and delivers once the agent
  is available

#### The originating process has changed

- **WHEN** a process check detects another foreground process in the origin pane
- **THEN** Zed shows an error and Relais stops sending input

### Display the reply in the matching thread

Relais SHALL display the agent's text response in the thread that sent the
request.

#### The agent replies

- **WHEN** the original agent returns text for a pending request
- **THEN** the corresponding Relais thread displays that text
- **AND** the reviewer can send a follow-up in the same thread

#### The reviewer cancels the request

- **WHEN** the reviewer cancels a pending request in Zed
- **THEN** Relais stops waiting and makes the review available for another
  request

#### The request deadline expires

- **WHEN** the request reaches its 15-minute deadline without an answer
- **THEN** the thread shows a timeout error

#### Zed disconnects with a request pending

- **WHEN** the ACP connection closes while a request is pending
- **THEN** Relais cancels the request and removes its files before exiting

#### The reviewer sends a second request while one is active

- **WHEN** another thread in the same review submits a request while one is
  already pending
- **THEN** the second request reports that the review is busy

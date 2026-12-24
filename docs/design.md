# Design

Relais separates the domain rules, application use cases, and adapters. Each
adapter has its own package under `internal/adapters/`.

```mermaid
flowchart LR
  CLI["CLI adapter"] --> App["Application use cases"]
  ACP["ACP adapter"] --> App
  App --> Domain["Domain"]
  App --> Ports["Outbound ports"]
  Ports --> Rex["Rex adapter"]
  Ports --> Files["Files adapter"]
  Ports --> Zed["Zed adapter"]
```

The application controls request routing, cancellation and cleanup. The adapters
implement protocol conversion, process execution, and file operations. The
application tests use GoMock to verify the interactions across the ports, and
adapter tests exercise their external interfaces.

## Lifecycle

The Rex action captures the focused terminal's session ID, block ID, foreground
process ID, agent name, and Git repository. It starts the Go launcher as a
detached process.

The launcher takes an OS file lock for the Rex session and pane. This prevents
another launcher from opening a duplicate review after Rex reloads its config.
The launcher creates a temporary Zed data directory with copies of personal
settings, key bindings, the installed extensions, and the extension index. It
links to the usual Zed installation's `extensions/work` directory when present,
so all windows share downloaded language servers and other extension work files.
It registers Relais as a custom external agent using the bundled executable and
captured origin, and launches Zed with `ZED_STATELESS=1`. Zed uses an in-memory
database in this mode. The review profile disables Zed application updates. The
launcher reports the fullscreen result on stdout. The Rex action reads the first
complete line for up to 15 seconds and reports a warning if macOS denies access.
The detached launcher keeps the review running. Closing the last window makes
the dedicated process exit and the launcher removes the temporary directory.

## Request and reply

`cmd+alt+n` creates a Relais thread. Each `cmd+>` adds an editor selection to
the active thread's draft. Zed starts the configured ACP subprocess to handle
the conversation. Each submitted prompt creates its own request directory
containing the ACP content blocks and reply instructions. The Rex terminal
receives a one-line reference to the file.

```mermaid
sequenceDiagram
  participant Zed
  participant Relais
  participant Rex
  participant Agent
  Zed->>Relais: ACP session/prompt
  Relais->>Rex: Paste request reference and press Enter
  Rex->>Agent: Prompt in original terminal
  Agent->>Relais: Publish reply file
  Relais-->>Zed: ACP session/update (agent_message_chunk)
  Relais-->>Zed: Prompt response (end_turn)
```

The helper publishes a response file atomically:

```sh
relais reply --response /path/from/request/response.json --kind text <<'EOF'
The function validates the request before writing to disk.
EOF
```

The original agent can read or edit project files as directed by the user. The
reply is displayed as an Agent Panel message. A lock on the review directory
prevents different ACP subprocesses from submitting concurrent requests to the
same agent. If the origin agent is busy, Relais waits until it can accept the
request within the prompt deadline, checking the foreground process each time.
Relais checks the PID again before pasting the request and before submitting it.
On ACP disconnect, Relais cancels the active request and waits for its files to
be removed before exiting.

## Limitations

- The agent must have access to the project, host temporary directory, and
  bundled executable. It must follow the reply instructions and may require tool
  authorization according to its own configuration.
- Requests time out after 15 minutes. Cancelling a prompt stops waiting for the
  reply. The original agent controls cancellation of its own work.
- macOS Accessibility and Automation permissions are necessary for the launcher
  to automatically enter fullscreen.
- An agent session may change within the same process, for example after a
  command that starts a new conversation.
- Rex delivers input to a pane without an atomic PID precondition. A foreground
  process can change between the final check and delivery of an input event.

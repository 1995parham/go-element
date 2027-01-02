# go-element

<p align="center">
<img alt="go-element: let an AI agent read and send your encrypted Matrix messages. A panda and a robot hold up screens that show the same seven pictures, as in a Matrix device verification." src="docs/images/banner.webp" width="100%">
</p>

[![test](https://img.shields.io/github/actions/workflow/status/1995parham/go-element/test.yaml?branch=main&style=flat-square&logo=githubactions&logoColor=white&label=test)](https://github.com/1995parham/go-element/actions/workflows/test.yaml)
[![codeql](https://img.shields.io/github/actions/workflow/status/1995parham/go-element/codeql.yml?branch=main&style=flat-square&logo=github&label=codeql)](https://github.com/1995parham/go-element/actions/workflows/codeql.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/1995parham/go-element?style=flat-square&logo=go&logoColor=white&color=5AA9FF)](go.mod)
[![MCP server](https://img.shields.io/badge/MCP-server-7B61E8?style=flat-square&logo=modelcontextprotocol&logoColor=white)](https://modelcontextprotocol.io)
[![Matrix](https://img.shields.io/badge/Matrix-encrypted-19B5B0?style=flat-square&logo=matrix&logoColor=white)](https://matrix.org)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-F0527A?style=flat-square)](LICENSE)

An [MCP](https://modelcontextprotocol.io) server that lets an AI agent read and send **end-to-end encrypted** Matrix / Element messages as you. It is one Go binary built on [mautrix-go](https://github.com/mautrix/go) and the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).

- 🔐 **Encrypted both ways.** It decrypts history, including rooms from before this device existed, and refuses to send plaintext into an encrypted room.
- ✋ **Nothing is sent by accident.** `send` and `send_file` are dry runs until the agent passes `yes: true`.
- 🎯 **The right room.** It finds a room by id, alias, person or name. An ambiguous name lists the candidates instead of guessing.
- 📦 **Easy to install.** One `go install`, with no `libolm` and no Python.

## What it looks like

<p align="center">
<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/images/demo-light.svg">
  <img alt="An agent finds a new message from Ada, shows a dry run of the reply with the room and its 2 members, and sends it encrypted after the user says yes." src="docs/images/demo-dark.svg" width="100%">
</picture>
</p>

The picture is an example with made-up names. The agent asks before it sends because the server tells it to, and the dry run shows where the message would go.

## Quick start

You need Go 1.27.5 or later and a C compiler.

**1. Install it and log in.** This makes a new device called "go-element" on your account. The password comes from a prompt, a pipe or `GO_ELEMENT_PASSWORD`.

```sh
go install github.com/1995parham/go-element/cmd/go-element@latest
go-element login --homeserver https://matrix.example.org --user alice
```

**2. Restore your old messages and verify the device.** Both commands read your recovery key from standard input, so any password manager that prints it works. Without this step the agent cannot read old encrypted messages, and other clients show the device as unverified.

```sh
gopass show -o path/to/recovery-key | go-element import-keys
gopass show -o path/to/recovery-key | go-element verify
```

**3. Check it, and give it to your agent.** This is the command for Claude Code; any MCP client can run `go-element mcp`.

```sh
go-element whoami
go-element verify --status
claude mcp add element -- go-element mcp
```

> [!WARNING]
> Never copy the state directory, `~/.local/state/go-element`, to another machine. Two copies of one device break each other's encryption sessions. Log in again there instead.

> [!IMPORTANT]
> The recovery key and the session file are as sensitive as your password. Do not put them in a repository.

The state directory holds `session.json` (the access token, mode 0600) and `crypto.db` (the device keys). Change it with `--dir` or `GO_ELEMENT_DIR`.

## Tools

| Tool | Arguments | What it does |
| --- | --- | --- |
| `whoami` | | account and device the server acts as |
| `rooms` | `unread?`, `query?` | joined rooms with member and unread counts, unread first |
| `members` | `room` | joined members of a room |
| `history` | `room`, `limit?` (default 20, max 200) | newest messages, oldest first, decrypted when this device has the keys |
| `send` | `room`, `text`, `yes?` | Markdown message. **Dry run unless `yes: true`**; the dry run returns the resolved room and member count |
| `send_file` | `room`, `path`, `name?`, `yes?` | upload a local file (absolute path, up to 50 MiB) as an `m.file`; in an encrypted room the file is encrypted before upload. **Dry run unless `yes: true`**; the dry run returns the room, file name and size |
| `mark_read` | `room` | mark a room read up to its latest event |
| `verification` | | this device's verification state, and the emojis while `comparing` |
| `verification_confirm` | `match` | answer a pending emoji comparison; `true` only after you compared the emojis |

`room` is a room id (`!abc:server`), an alias (`#team:server`), a user (`alice` or `@alice:server`, meaning the two-member DM with them) or a room name (exact match first, then a unique substring).

## How it works

```mermaid
flowchart LR
    agent(["🤖 MCP client"]) -- stdio --> mcp["go-element mcp<br/>tool handlers"]
    mcp --> client["mautrix client"]
    client -- HTTPS --> hs(["Matrix homeserver"])
    client <--> crypto["crypto helper<br/>Olm and Megolm in pure Go"]
    crypto <--> db[("crypto.db<br/>SQLite")]

    classDef blue fill:#5AA9FF,stroke:#1559B0,color:#10322D
    classDef green fill:#3DC48B,stroke:#0B7A4B,color:#10322D
    classDef yellow fill:#FFC53D,stroke:#8A5A00,color:#10322D
    classDef orange fill:#FF8A3D,stroke:#B04A00,color:#10322D
    class agent blue
    class mcp,client green
    class crypto,db yellow
    class hs orange
```

- `internal/infra/matrix` wraps the Matrix client: session, rooms, history, send and key-backup restore.
- `internal/infra/mcpserver` registers the MCP tools. It holds no Matrix logic.
- `internal/cmd` is the CLI (`login`, `import-keys`, `verify`, `listen`, `whoami`, `mcp`).
- `mcp` logs to **stderr** only, because stdout carries the MCP protocol.

## Encryption notes

<details>
<summary><b>Restoring old room keys</b></summary>

`import-keys` unlocks secret storage with your recovery key, takes the backup key out of it and imports every session from the latest server-side backup. Run it again later to pick up newer backups.

</details>

<details>
<summary><b>Verifying the device, with the recovery key or with emojis</b></summary>

`verify` imports your cross-signing keys from secret storage with the recovery key, then signs this device and your master key. Other clients then show the session as verified. `verify --status` only reports, and exits non-zero while the device is unverified.

`listen` is the interactive way: it waits for a verification request from your own other session (Element: Settings > Sessions > go-element > Verify session), prints the emojis, and confirms when you type `y`.

`mcp` answers those requests too, while it serves. It accepts a request from your own account only and starts emoji (SAS) verification. Because stdin carries MCP, the comparison goes through two tools: `verification` shows the state (`idle`, `requested`, `ready`, `comparing`, `done`, `failed`) and the emojis, and `verification_confirm` with `match: true` confirms. Confirm only after you compared the emojis yourself; an unanswered comparison fails after 5 minutes.

</details>

<details>
<summary><b>Sending into an encrypted room</b></summary>

`send` and `send_file` read the room's state from the server before every send and **refuse to send plaintext into an encrypted room**; `send_file` uploads only ciphertext there. (An early build sent plaintext because its state cache had not seen the room's encryption event.)

</details>

<details>
<summary><b>What <code>[undecryptable: ...]</code> means</b></summary>

`[undecryptable: ...]` means this device does not have that room key: the message is newer than the last backup and its sender has not shared the key.

</details>

<details>
<summary><b>Why the build needs a C compiler</b></summary>

mautrix-go uses goolm, a pure-Go Olm, by default, so `libolm` is not needed and the build takes no tags. SQLite (the crypto store) still needs cgo, so building needs a C compiler.

</details>

## Development

```sh
just build   # go build
just test    # go test -race ./...
just lint    # golangci-lint run
```

Tests run against an in-process fake homeserver, so they need no network. CI runs lint, tests with the race detector, a build and CodeQL on every push and pull request.

## License

[Apache-2.0](LICENSE)

The illustration in the banner was made with an image model.

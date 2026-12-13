# Ember Pass

One fox, five coins, one life. A Go process runs the game in the Spinbox time travel demo. The browser draws the world and sends keystrokes. The game has no save button, no continue and no restore endpoint.

## Play locally

You'll need Go 1.24 or newer. The game uses only the standard library.

```sh
git clone https://github.com/aledbf/ember-pass.git
cd ember-pass
go test ./...
go build -o jump .
./jump -listen 127.0.0.1:8080
```

Open [localhost:8080](http://127.0.0.1:8080). Move with the left and right arrows. Press Space or Up to jump. Reach the gate across the lava.

Every tab shares the same game. Anyone who can reach the server can control the fox, so keep it on loopback or behind an authenticated port.

## Try to undo a fall

1. Collect three coins and stop before the gap. Release the keys. In another shell, run `curl -s http://127.0.0.1:8080/state`. Record the `runID`, `pid`, `score` and `x`.
2. Walk into the lava. Reload the page or open it in another browser. The server still reports `"status":"over"` and zero lives.
3. Stop the process with Ctrl+C and launch it again. The fox starts at the left edge with zero coins and a new random run ID. An operating system can reuse a PID, which is why the run ID matters.

## Reproduce the Spinbox demo

Run the binary in a Linux workspace in a detached session such as tmux. Use `./jump -listen :8080` and publish port 8080 privately through Spinbox. Open the published URL and inspect the responses to `/state` in the browser's Network panel.

After collecting three coins, take a workspace snapshot **including memory**. Wait for the snapshot to finish. Fall into the lava, then restore that snapshot in Spinbox. The browser retries the connection. Compare the run ID, PID, position, lives and score with the values before the fall. The tick counter keeps advancing once the machine resumes.

The game itself never asks Spinbox to do anything. Restoring the VM brings back the running process with its in-memory state. A disk-only snapshot cannot recover that state from a save file because the game never writes one.

## Read the code

- [main.go](main.go) creates one game, advances physics and serves three routes. The only input fields are left, right and jump. Once the game ends, further input cannot change the outcome.
- [page.html](page.html) draws the sprites, polls the server and sends key changes. The Go binary embeds this page.
- [main_test.go](main_test.go) exercises both jumps with different input delays and checks that a finished game stays finished.

# track-my-builds

A local tool for one developer: plan projects, record what happens, and see where the effort goes. The plan is in [docs](docs/README.md).

## Start

Needs [Go](https://go.dev/dl/) 1.27 or later, [Node.js](https://nodejs.org) and Git Bash (part of Git for Windows).

In Git Bash:

```bash
./start.sh
```

In PowerShell, where plain `bash` may open WSL instead:

```powershell
& "C:\Program Files\Git\bin\bash.exe" start.sh
```

It installs packages the first time, rebuilds the screens if they changed, starts the program and opens http://127.0.0.1:7410. Press Ctrl+C to stop, and run it again after changing any code. Only this computer can connect.

## While developing

| To | Run |
|---|---|
| Test the Go code | `go test ./...` |
| See screen changes at once | `go run . -open=false`, then `npm --prefix web run dev` in a second terminal |
| Rebuild the screens | `npm --prefix web run build` |

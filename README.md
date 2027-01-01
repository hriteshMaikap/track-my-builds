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

Your data is in `.track-my-builds/tmb.db` in your home folder, outside OneDrive.

## Back up and restore

```bash
bin/tmb.exe -backup
```

This saves a complete copy in `.track-my-builds/backups` and prints its name. It also works while the program is running. Don't copy `tmb.db` by hand: the newest changes may still be in a second file.

To put a backup back, stop the program with Ctrl+C and give the name:

```bash
bin/tmb.exe -restore tmb-2027-01-01-203321.db
```

What was there before is saved first, so this can be undone. A full path works too, for example on another computer. Add `-sample` to either command for the example project.

## Run it without this folder

`start.sh` builds `bin/tmb.exe`, which has everything in it. Copy it anywhere on a Windows computer and run it. It needs no Go, Node.js or other files. Git is only needed to show commits.

## The example project

To try things without touching your data, run `./start.sh -sample`. It opens an example project at http://127.0.0.1:7411, kept in its own file, `sample.db`. Delete that file to start the example again.

## While developing

| To | Run |
|---|---|
| Test the Go code | `go test ./...` |
| See screen changes at once | `./start.sh -open=false`, then `npm --prefix web run dev` in a second terminal |
| Build and start again after a change | `./start.sh` |

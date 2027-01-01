// Command tmb runs track-my-builds on this computer.
package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"trackmybuilds/internal/sample"
	"trackmybuilds/internal/server"
	"trackmybuilds/internal/store"
)

// main only reports failure. The work is in run, which can return an error.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tmb:", err)
		os.Exit(1)
	}
}

func run() error {
	port := flag.Int("port", 0, "port to listen on (default 7410, or 7411 with -sample)")
	open := flag.Bool("open", true, "open the browser")
	dbPath := flag.String("db", "", "database file (default: in .track-my-builds in your home folder)")
	useSample := flag.Bool("sample", false, "open an example project, kept in its own database file")
	makeBackup := flag.Bool("backup", false, "save a copy of your data, also while the program is running, then stop")
	restoreFrom := flag.String("restore", "", "put back this backup, then stop")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("%q is not an option. See -help", flag.Arg(0))
	}

	file, defaultPort := "tmb.db", 7410
	if *useSample {
		file, defaultPort = "sample.db", 7411
	}
	if *port == 0 {
		*port = defaultPort
	}

	if *dbPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("could not find your home folder: %w", err)
		}
		*dbPath = filepath.Join(home, ".track-my-builds", file)
	}

	if *makeBackup {
		file, err := store.Backup(*dbPath)
		if err != nil {
			return err
		}
		fmt.Println("Saved a backup:", file)
		return nil
	}

	// 127.0.0.1 means only this computer can connect.
	address := fmt.Sprintf("127.0.0.1:%d", *port)
	url := "http://" + address
	listener, err := net.Listen("tcp", address)
	if err != nil && isRunning(url) {
		if *restoreFrom != "" {
			return errors.New("track-my-builds is running. Stop it with Ctrl+C, then restore again")
		}
		fmt.Println("track-my-builds is already running at", url)
		if *open {
			return openBrowser(url)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("could not start on %s (another program may be using it): %w", address, err)
	}

	if *restoreFrom != "" {
		return restore(*dbPath, *restoreFrom)
	}

	web, err := screens()
	if err != nil {
		return err
	}
	data, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer data.Close()
	if *useSample {
		if err := sample.Load(data); err != nil {
			return fmt.Errorf("could not load the example project: %w", err)
		}
	}

	fmt.Println("track-my-builds is running at", url)
	fmt.Println("Your data is in", *dbPath)
	fmt.Println("Press Ctrl+C to stop.")

	if *open {
		// Not being able to open a browser is no reason to stop.
		if err := openBrowser(url); err != nil {
			fmt.Println("Open the address above in your browser.")
		}
	}

	return http.Serve(listener, server.New(web, data))
}

// restore puts back a backup, given as a path or as a name in the backup folder.
func restore(dbPath, from string) error {
	if filepath.Base(from) == from {
		from = filepath.Join(store.BackupFolder(dbPath), from)
	}
	saved, err := store.Restore(dbPath, from)
	if err != nil {
		return err
	}
	fmt.Println("Restored", from)
	if saved != "" {
		fmt.Println("What was there before is saved in", saved)
	}
	return nil
}

// isRunning says whether track-my-builds is what answers at url.
func isRunning(url string) bool {
	client := http.Client{Timeout: 2 * time.Second}
	reply, err := client.Get(url + "/api/health")
	if err != nil {
		return false
	}
	defer reply.Body.Close()
	body := make([]byte, 200)
	n, _ := reply.Body.Read(body)
	return reply.StatusCode == http.StatusOK && strings.Contains(string(body[:n]), "goVersion")
}

// openBrowser opens url in the default browser on Windows.
func openBrowser(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

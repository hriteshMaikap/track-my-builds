// Command tmb runs track-my-builds on this computer.
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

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
	flag.Parse()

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

	// 127.0.0.1 means only this computer can connect.
	address := fmt.Sprintf("127.0.0.1:%d", *port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("could not start on %s (is it already running?): %w", address, err)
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

	url := "http://" + address
	fmt.Println("track-my-builds is running at", url)
	fmt.Println("Your data is in", *dbPath)
	fmt.Println("Press Ctrl+C to stop.")

	if *open {
		// Not being able to open a browser is no reason to stop.
		if err := openBrowser(url); err != nil {
			fmt.Println("Open the address above in your browser.")
		}
	}

	return http.Serve(listener, server.New("web/dist", data))
}

// openBrowser opens url in the default browser on Windows.
func openBrowser(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// Command tmb runs track-my-builds on this computer.
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"

	"trackmybuilds/internal/server"
)

// main only reports failure. The work is in run, which can return an error.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tmb:", err)
		os.Exit(1)
	}
}

func run() error {
	port := flag.Int("port", 7410, "port to listen on")
	open := flag.Bool("open", true, "open the browser")
	flag.Parse()

	// 127.0.0.1 means only this computer can connect.
	address := fmt.Sprintf("127.0.0.1:%d", *port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("could not start on %s (is it already running?): %w", address, err)
	}

	url := "http://" + address
	fmt.Println("track-my-builds is running at", url)
	fmt.Println("Press Ctrl+C to stop.")

	if *open {
		// Not being able to open a browser is no reason to stop.
		if err := openBrowser(url); err != nil {
			fmt.Println("Open the address above in your browser.")
		}
	}

	return http.Serve(listener, server.New("web/dist"))
}

// openBrowser opens url in the default browser on Windows.
func openBrowser(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

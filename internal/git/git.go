// Package git reads commits from a repo on this computer, by running git.
// It only reads: it never changes a repo or connects to GitHub.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Commit is one commit as git tells it.
type Commit struct {
	SHA         string
	Message     string
	CommittedAt time.Time
	Additions   int
	Deletions   int
}

// Log is what a repo holds now.
type Log struct {
	Pushed map[string]bool // every commit there is, and whether it has been pushed
	New    []Commit        // the ones that weren't known yet, the newest first
}

// RepoError says why a folder can't be used, in words for the screen.
type RepoError string

func (e RepoError) Error() string { return string(e) }

// patience is how long one git command may take.
const patience = time.Minute

// Check makes sure that a folder is the top of a repo, and returns its path
// written the standard way.
func Check(folder string) (string, error) {
	folder = strings.Trim(strings.TrimSpace(folder), `"`) // Windows copies paths in quotes
	if !filepath.IsAbs(folder) {
		return "", RepoError(`Type the full path, such as C:\code\my-app.`)
	}
	folder = filepath.Clean(folder)
	here, err := os.Stat(folder)
	if err != nil || !here.IsDir() {
		return "", RepoError("There is no folder at " + folder + ".")
	}
	top, err := run(folder, "", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	top = filepath.FromSlash(strings.TrimSpace(top))
	above, err := os.Stat(top)
	if err != nil {
		return "", err
	}
	if !os.SameFile(here, above) { // the same folder can be written in several ways
		return "", RepoError("That folder is inside a repo. Use the top one: " + top)
	}
	return folder, nil
}

// Read lists the commits on every branch, here and as last fetched. Only the
// ones that aren't in known are read in full, which keeps refreshing quick.
func Read(folder string, known map[string]bool) (Log, error) {
	log := Log{Pushed: map[string]bool{}}
	// A repo has .git at its top. Looking for it is much quicker than Check.
	if _, err := os.Stat(filepath.Join(folder, ".git")); err != nil {
		return log, RepoError("There is no repo at " + folder + " any more.")
	}
	// HEAD matters while an older commit is checked out, on no branch. In an
	// empty repo it is nothing at all, which --ignore-missing allows.
	all, err := run(folder, "", "rev-list", "--ignore-missing", "--branches", "--remotes", "HEAD")
	if err != nil {
		return log, err
	}
	waiting, err := run(folder, "", "rev-list", "--ignore-missing", "--branches", "HEAD", "--not", "--remotes")
	if err != nil {
		return log, err
	}

	var unread []string
	for _, sha := range strings.Fields(all) {
		log.Pushed[sha] = true
		if !known[sha] {
			unread = append(unread, sha)
		}
	}
	for _, sha := range strings.Fields(waiting) {
		log.Pushed[sha] = false
	}
	if len(unread) == 0 {
		return log, nil // git would take an empty list to mean the latest commit
	}

	// A zero byte can't be in a message, so it is safe to split on. The rest
	// keeps the user's own git settings from changing the format.
	text, err := run(folder, strings.Join(unread, "\n"), "log", "--no-walk=unsorted", "--stdin",
		"--format=%x00%H%x00%cI%x00%B%x00", "--encoding=UTF-8", "--numstat", "--find-renames", "--root",
		"--diff-merges=off", "--no-ext-diff", "--no-textconv", "--no-show-signature", "--no-color")
	if err != nil {
		return log, err
	}
	log.New, err = readCommits(text)
	return log, err
}

// readCommits takes apart what git log wrote: for each commit its SHA, date,
// message and changed files, with a zero byte before each of them.
func readCommits(text string) ([]Commit, error) {
	parts := strings.Split(text, "\x00")[1:]
	if len(parts)%4 != 0 {
		return nil, fmt.Errorf("git log gave %d parts, which is not 4 for each commit", len(parts))
	}
	var commits []Commit
	for ; len(parts) > 0; parts = parts[4:] {
		at, err := time.Parse(time.RFC3339, parts[1])
		if err != nil {
			return nil, err
		}
		c := Commit{SHA: parts[0], CommittedAt: at, Message: strings.TrimSpace(strings.ToValidUTF8(parts[2], "?"))}
		for line := range strings.Lines(parts[3]) {
			// Lines added, lines removed, file name. An image has - for both,
			// which Atoi turns into 0.
			counts := strings.SplitN(line, "\t", 3)
			if len(counts) == 3 {
				added, _ := strconv.Atoi(counts[0])
				removed, _ := strconv.Atoi(counts[1])
				c.Additions += added
				c.Deletions += removed
			}
		}
		commits = append(commits, c)
	}
	return commits, nil
}

var (
	remoteLine = regexp.MustCompile(`(?m)^(\S+)\t(\S+) \(fetch\)`)
	onGitHub   = regexp.MustCompile(`^(?:https://(?:[^@/]+@)?|ssh://git@|git@)github\.com[:/]([\w.-]+)/([\w.-]+?)(?:\.git)?/?$`)
)

// WebPage returns the repo's page on GitHub, or nothing if it has none.
func WebPage(folder string) string {
	text, err := run(folder, "", "remote", "-v")
	if err != nil {
		return ""
	}
	page := ""
	for _, remote := range remoteLine.FindAllStringSubmatch(text, -1) {
		found := gitHubPage(remote[2])
		if found != "" && (page == "" || remote[1] == "origin") {
			page = found
		}
	}
	return page
}

// gitHubPage turns an address git uses into the page to open. A password in
// the address is left out.
func gitHubPage(address string) string {
	parts := onGitHub.FindStringSubmatch(address)
	if parts == nil {
		return ""
	}
	return "https://github.com/" + parts[1] + "/" + parts[2]
}

// oneAtATime is held while git runs. On Windows, several starting together
// sometimes wait 5 seconds for each other, while one alone takes 0.2.
var oneAtATime sync.Mutex

// run runs git in a folder, gives it input, and returns what it wrote.
func run(folder, input string, args ...string) (string, error) {
	oneAtATime.Lock()
	defer oneAtATime.Unlock()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	command := exec.CommandContext(ctx, "git", append([]string{"-C", folder}, args...)...)
	command.Stdin = strings.NewReader(input)
	for _, setting := range os.Environ() {
		// These two would point git to another repo.
		if !strings.HasPrefix(setting, "GIT_DIR=") && !strings.HasPrefix(setting, "GIT_WORK_TREE=") {
			command.Env = append(command.Env, setting)
		}
	}
	command.Env = append(command.Env, "LC_ALL=C") // problems in English, to be recognised below
	var out, problem bytes.Buffer
	command.Stdout, command.Stderr = &out, &problem

	err := command.Run()
	said := problem.String()
	switch {
	case err == nil:
		return out.String(), nil
	case errors.Is(err, exec.ErrNotFound):
		return "", RepoError("Git isn't installed, or can't be found.")
	case ctx.Err() != nil:
		return "", RepoError("Git took too long to answer. Try again.")
	case strings.Contains(said, "not a git repository"), strings.Contains(said, "must be run in a work tree"):
		return "", RepoError("That folder isn't a repo. Run git init in it first.")
	case strings.Contains(said, "dubious ownership"):
		return "", RepoError("Git doesn't trust that folder, because another user owns it.")
	}
	return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(said))
}

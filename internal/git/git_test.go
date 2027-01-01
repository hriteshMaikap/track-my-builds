package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// repo is a real repo in a folder that is thrown away after the test.
type repo struct {
	t      *testing.T
	folder string
}

func newRepo(t *testing.T) repo {
	t.Helper()
	r := repo{t, t.TempDir()}
	r.git("init", "-q", "-b", "main")
	return r
}

// git runs git as the user would, but without the user's own settings.
func (r repo) git(args ...string) string {
	r.t.Helper()
	command := exec.Command("git", append([]string{"-C", r.folder, "-c", "user.name=Test", "-c", "user.email=test@example.com"}, args...)...)
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	out, err := command.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit writes a file and commits it.
func (r repo) commit(file, text, message string) string {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.folder, file), []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", ".")
	r.git("commit", "-q", "-m", message)
	return r.git("rev-parse", "HEAD")
}

func (r repo) read(known map[string]bool) Log {
	r.t.Helper()
	log, err := Read(r.folder, known)
	if err != nil {
		r.t.Fatal(err)
	}
	return log
}

func messages(log Log) string {
	var all []string
	for _, c := range log.New {
		all = append(all, c.Message)
	}
	slices.Sort(all)
	return strings.Join(all, "|")
}

func TestCheck(t *testing.T) {
	r := newRepo(t)
	inside := filepath.Join(r.folder, "inside")
	plain := t.TempDir()
	if err := os.Mkdir(inside, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, typed := range []string{r.folder, r.folder + string(filepath.Separator), ` "` + r.folder + `" `, filepath.ToSlash(r.folder)} {
		if got, err := Check(typed); err != nil || got != filepath.Clean(r.folder) {
			t.Errorf("Check(%q) = %q, %v", typed, got, err)
		}
	}
	for typed, want := range map[string]string{
		inside:                          "inside a repo",
		plain:                           "isn't a repo",
		filepath.Join(plain, "no"):      "no folder",
		"code":                          "full path",
		"":                              "full path",
		filepath.Join(r.folder, ".git"): "isn't a repo",
	} {
		if _, err := Check(typed); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Check(%q) = %v, want %q", typed, err, want)
		}
	}
}

func TestReadEmptyRepo(t *testing.T) {
	if log := newRepo(t).read(nil); len(log.Pushed) != 0 || len(log.New) != 0 {
		t.Errorf("an empty repo gave %+v", log)
	}
}

func TestReadRepoThatIsGone(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "gone")
	if _, err := Read(folder, nil); err == nil || !strings.Contains(err.Error(), "any more") {
		t.Errorf("error = %v", err)
	}
}

func TestReadCommits(t *testing.T) {
	r := newRepo(t)
	first := r.commit("a.txt", "one\ntwo\n", "First\n\nWith a second paragraph, \"quotes\" and ünïcode.")
	second := r.commit("a file.txt", "1\n2\n3\n", "Second")
	r.commit("a.txt", "one\n", "Third")
	r.commit("picture.bin", "\x00\x01\x02", "Picture")

	log := r.read(nil)
	if len(log.New) != 4 || log.New[0].Message != "Picture" {
		t.Fatalf("read %d commits, the newest %q", len(log.New), log.New[0].Message)
	}
	oldest := log.New[3]
	if oldest.SHA != first || oldest.Additions != 2 || !strings.HasSuffix(oldest.Message, "\"quotes\" and ünïcode.") || oldest.CommittedAt.IsZero() {
		t.Errorf("the first commit is %+v", oldest)
	}
	if third := log.New[1]; third.Additions != 0 || third.Deletions != 1 {
		t.Errorf("the third commit has +%d -%d, want +0 -1", third.Additions, third.Deletions)
	}

	log = r.read(map[string]bool{first: true, second: true})
	if got := messages(log); got != "Picture|Third" || len(log.Pushed) != 4 {
		t.Errorf("with two known, read %q of %d", got, len(log.Pushed))
	}
}

func TestReadBranchesAndMerges(t *testing.T) {
	r := newRepo(t)
	r.commit("a.txt", "a\n", "Base")
	r.git("switch", "-q", "-c", "side")
	r.commit("b.txt", "b\n", "On the side")
	r.git("switch", "-q", "main")
	r.commit("c.txt", "c\n", "On main")
	r.git("merge", "-q", "--no-ff", "-m", "Merge the side", "side")
	r.git("switch", "-q", "-c", "unmerged")
	r.commit("d.txt", "d\n", "Not merged")
	r.git("switch", "-q", "--detach", "main")
	r.commit("e.txt", "e\n", "On no branch")

	log := r.read(nil)
	if got := messages(log); got != "Base|Merge the side|Not merged|On main|On no branch|On the side" {
		t.Errorf("read %q", got)
	}
	for _, c := range log.New {
		want := 1
		if c.Message == "Merge the side" {
			want = 0 // what it brings in counts once, on the commits themselves
		}
		if c.Additions != want {
			t.Errorf("%s: %d added, want %d", c.Message, c.Additions, want)
		}
	}
}

func TestPushed(t *testing.T) {
	r := newRepo(t)
	remote := t.TempDir()
	r.git("init", "-q", "--bare", remote)
	r.git("remote", "add", "origin", remote)
	first := r.commit("a.txt", "a\n", "First")
	if r.read(nil).Pushed[first] {
		t.Error("the first commit counts as pushed before the push")
	}
	r.git("push", "-q", "origin", "main")
	second := r.commit("a.txt", "b\n", "Second")
	if log := r.read(nil); !log.Pushed[first] || log.Pushed[second] || len(log.Pushed) != 2 {
		t.Errorf("after the push: %v", log.Pushed)
	}
}

// The user's own settings can make git log write something else.
func TestReadIgnoresSettings(t *testing.T) {
	r := newRepo(t)
	r.commit("a.txt", "a\n", "First")
	for _, setting := range [][2]string{
		{"log.showSignature", "true"}, {"color.ui", "always"}, {"log.showRoot", "false"}, {"format.pretty", "oneline"}, {"diff.external", "false"},
	} {
		r.git("config", setting[0], setting[1])
	}
	if log := r.read(nil); len(log.New) != 1 || log.New[0].Message != "First" || log.New[0].Additions != 1 {
		t.Errorf("read %+v", log.New)
	}
}

func TestWebPage(t *testing.T) {
	const page = "https://github.com/me/my.app"
	for address, want := range map[string]string{
		"https://github.com/me/my.app.git":           page,
		"https://github.com/me/my.app":               page,
		"https://me:secret@github.com/me/my.app.git": page,
		"git@github.com:me/my.app.git":               page,
		"ssh://git@github.com/me/my.app.git":         page,
		"https://gitlab.com/me/my.app.git":           "",
		"https://github.com.example.com/me/app":      "",
		"https://example.com/github.com/me/app":      "",
		`C:\repos\my.app`:                            "",
	} {
		if got := gitHubPage(address); got != want {
			t.Errorf("gitHubPage(%q) = %q, want %q", address, got, want)
		}
	}

	r := newRepo(t)
	if got := WebPage(r.folder); got != "" {
		t.Errorf("without a remote: %q", got)
	}
	r.git("remote", "add", "a-fork", "https://github.com/other/app.git")
	r.git("remote", "add", "origin", "git@github.com:me/my.app.git")
	if got := WebPage(r.folder); got != page {
		t.Errorf("WebPage = %q, want origin's", got)
	}
}

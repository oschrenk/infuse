package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5"
)

func TestRemoveExclude(t *testing.T) {
	cases := []struct {
		name, before, remove, after string
	}{
		{"middle line", "# c\na\ntasks/X.md\nb\n", "tasks/X.md", "# c\na\nb\n"},
		{"absent line", "a\nb\n", "tasks/X.md", "a\nb\n"},
		{"prefix collision", "tasks/done/X.md\ntasks/X.md\n", "tasks/X.md", "tasks/done/X.md\n"},
		{"substring collision", "tasks/X.md\nX.md\n", "X.md", "tasks/X.md\n"},
		{"last line without newline", "a\ntasks/X.md", "tasks/X.md", "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if _, err := git.PlainInit(dir, false); err != nil {
				t.Fatal(err)
			}
			excludePath := filepath.Join(dir, ".git", "info", "exclude")
			if err := os.MkdirAll(filepath.Dir(excludePath), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(excludePath, []byte(c.before), 0644); err != nil {
				t.Fatal(err)
			}
			repo, err := Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			if err := repo.RemoveExclude(c.remove); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(excludePath)
			if string(got) != c.after {
				t.Errorf("got %q, want %q", got, c.after)
			}
		})
	}
}

func TestRemoveExcludeMissingFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := git.PlainInit(dir, false); err != nil {
		t.Fatal(err)
	}
	repo, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.RemoveExclude("x"); err != nil {
		t.Fatal(err)
	}
}

func TestLoadWorktree(t *testing.T) {
	main := t.TempDir()
	wt := filepath.Join(t.TempDir(), "wt")
	for _, args := range [][]string{
		{"-C", main, "init", "-q"},
		{"-C", main, "remote", "add", "origin", "git@github.com:owner/repo.git"},
		{"-C", main, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"},
		{"-C", main, "worktree", "add", "-q", wt},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	repo, err := Load(wt)
	if err != nil {
		t.Fatal(err)
	}
	remote, err := repo.GetNormalizedRemote()
	if err != nil {
		t.Fatal(err)
	}
	if remote != "github.com/owner/repo" {
		t.Errorf("remote = %q, want github.com/owner/repo", remote)
	}
	root, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(wt)
	if root != want {
		t.Errorf("root = %q, want %q", root, want)
	}
	if err := repo.AddExclude("CLAUDE.md"); err != nil {
		t.Fatalf("AddExclude: %v", err)
	}
	got, _ := os.ReadFile(filepath.Join(main, ".git", "info", "exclude"))
	if !strings.Contains(string(got), "CLAUDE.md\n") {
		t.Errorf("main clone exclude = %q, want a CLAUDE.md line", got)
	}
}

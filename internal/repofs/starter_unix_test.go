//go:build unix

package repofs_test

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"

	"github.com/hypnotox/agentic-workflows/internal/artifactfs"
	"github.com/hypnotox/agentic-workflows/internal/effortfs"
)

func TestStarterWriteFailureAllowsRetry(t *testing.T) {
	// Confine the process-wide file size limit and signal handling to a child.
	if os.Getenv("AWF_TEST_SHORT_WRITE") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), "AWF_TEST_SHORT_WRITE=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("short write subprocess: %v\n%s", err, output)
		}
		return
	}

	root := t.TempDir()
	signal.Ignore(syscall.SIGXFSZ)
	var original syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &original); err != nil {
		t.Fatal(err)
	}
	limit := original
	limit.Cur = 1
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	if _, err := artifactfs.NewPlan(root, "retry"); !errors.Is(err, syscall.EFBIG) {
		t.Errorf("NewPlan() = %v, want file size failure", err)
	}
	if _, err := effortfs.New(root, "retry"); !errors.Is(err, syscall.EFBIG) {
		t.Errorf("New() = %v, want file size failure", err)
	}
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &original); err != nil {
		t.Fatal(err)
	}
	if slugs, err := effortfs.List(root); err != nil || len(slugs) != 0 {
		t.Errorf("List() after failed creation = %v, %v", slugs, err)
	}
	if _, err := artifactfs.NewPlan(root, "retry"); err != nil {
		t.Errorf("retry NewPlan(): %v", err)
	}
	if _, err := effortfs.New(root, "retry"); err != nil {
		t.Errorf("retry New(): %v", err)
	}
}

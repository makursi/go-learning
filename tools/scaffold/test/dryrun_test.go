package scaffoldtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDryRunPrintsPlanWithoutTouchingDisk(t *testing.T) {
	root := fakeRepo(t)

	stdout, stderr, code := runCLI(t, root, "exercise", "--dry-run", "02-concurrency", "channel", "swap")

	if code != 0 {
		t.Fatalf("退出码 = %d，想要 %d；stderr = %q", code, 0, stderr)
	}

	rel := "src/homework/02-concurrency/channel/01-swap/main.go"
	if !strings.Contains(stdout, "create "+rel) {
		t.Errorf("stdout 应报告将被创建的是 %s，得到 %q", rel, stdout)
	}

	if _, err := os.Stat(filepath.Join(root, "src")); !os.IsNotExist(err) {
		t.Errorf("--dry-run 不该在磁盘上留东西（src/ 被建出来了）")
	}
}

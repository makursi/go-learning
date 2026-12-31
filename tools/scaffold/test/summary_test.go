package scaffoldtest

import (
	"strings"
	"testing"
)

func TestSummaryReportsCreated(t *testing.T) {
	root := fakeRepo(t)

	stdout, stderr, code := runCLI(t, root, "exercise", "02-concurrency", "channel", "swap")
	if code != 0 {
		t.Fatalf("退出码 = %d；stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "1 created, 0 skipped") {
		t.Errorf("应汇总为 1 created, 0 skipped，得到 %q", stdout)
	}
}

func TestDryRunSummaryCountsThePlannedAction(t *testing.T) {
	root := fakeRepo(t)

	stdout, stderr, code := runCLI(t, root, "exercise", "--dry-run", "02-concurrency", "channel", "fruit-count")

	if code != 0 {
		t.Fatalf("退出码 = %d；stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "1 created, 0 skipped") {
		t.Errorf("--dry-run 的汇总应是计划值 1 created, 0 skipped，得到 %q", stdout)
	}
}

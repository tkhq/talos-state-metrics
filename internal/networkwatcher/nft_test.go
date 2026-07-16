package networkwatcher

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestNFTRulesetMonitorLogsOnlyOnHashChange(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	outputs := [][]byte{
		[]byte("table inet filter {}\n"),
		[]byte("table inet filter {}\n"),
		[]byte("table inet filter { chain input {} }\n"),
	}

	monitor := &nftRulesetMonitor{
		command: "nft",
		timeout: time.Second,
		runner: func(_ context.Context, command string, args ...string) ([]byte, error) {
			if command != "nft" {
				t.Fatalf("expected command nft, got %q", command)
			}
			if got := strings.Join(args, " "); got != "-a -s list ruleset" {
				t.Fatalf("expected nft list ruleset args, got %q", got)
			}
			if len(outputs) == 0 {
				t.Fatalf("runner called too many times")
			}
			output := outputs[0]
			outputs = outputs[1:]
			return output, nil
		},
	}

	for i := 0; i < 3; i++ {
		if err := monitor.check(context.Background(), logger); err != nil {
			t.Fatalf("check %d failed: %v", i, err)
		}
	}

	if got := strings.Count(logs.String(), "nft ruleset changed"); got != 2 {
		t.Fatalf("expected two ruleset change logs, got %d logs:\n%s", got, logs.String())
	}
}

func TestNormalizeRulesetIgnoresCounterValues(t *testing.T) {
	a := normalizeRuleset([]byte("table inet filter { counter packets 1 bytes 2 }\n"))
	b := normalizeRuleset([]byte("table inet filter { counter packets 99 bytes 1000 }\n"))

	if !bytes.Equal(a, b) {
		t.Fatalf("expected counter values to be normalized:\n%s\n%s", a, b)
	}
}

func TestNFTRulesetSnapshotOmitsRulesetAtInfo(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	monitor := &nftRulesetMonitor{
		command: "nft",
		timeout: time.Second,
		runner: func(context.Context, string, ...string) ([]byte, error) {
			return []byte(strings.Repeat("x", nftRulesetChunkBytes+1)), nil
		},
	}

	if err := monitor.snapshot(context.Background(), logger, "probe_failure"); err != nil {
		t.Fatalf("snapshot failed: %v", err)
	}

	if got := strings.Count(logs.String(), "nft ruleset snapshot"); got != 1 {
		t.Fatalf("expected one snapshot summary, got %d logs:\n%s", got, logs.String())
	}
	if !strings.Contains(logs.String(), "reason=probe_failure") {
		t.Fatalf("expected snapshot reason in logs:\n%s", logs.String())
	}
	if strings.Contains(logs.String(), "ruleset=") {
		t.Fatalf("expected info snapshot log to omit ruleset:\n%s", logs.String())
	}
}

func TestNFTRulesetSnapshotChunksRulesetAtDebug(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	monitor := &nftRulesetMonitor{
		command: "nft",
		timeout: time.Second,
		runner: func(context.Context, string, ...string) ([]byte, error) {
			return []byte(strings.Repeat("x", nftRulesetChunkBytes+1)), nil
		},
	}

	if err := monitor.snapshot(context.Background(), logger, "probe_failure"); err != nil {
		t.Fatalf("snapshot failed: %v", err)
	}

	if got := strings.Count(logs.String(), "nft ruleset snapshot chunk"); got != 2 {
		t.Fatalf("expected two debug snapshot chunks, got %d logs:\n%s", got, logs.String())
	}
	if !strings.Contains(logs.String(), "ruleset=") {
		t.Fatalf("expected debug snapshot chunks to include ruleset:\n%s", logs.String())
	}
}

func TestNFTRulesetMonitorWrapsRunnerError(t *testing.T) {
	expectedErr := errors.New("boom")
	monitor := &nftRulesetMonitor{
		command: "nft",
		timeout: time.Second,
		runner: func(context.Context, string, ...string) ([]byte, error) {
			return nil, expectedErr
		},
	}

	err := monitor.check(context.Background(), nil)
	if err == nil {
		t.Fatalf("expected check to fail")
	}
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped runner error, got %v", err)
	}
}

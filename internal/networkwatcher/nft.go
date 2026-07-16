package networkwatcher

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

const nftRulesetChunkBytes = 12_000

type commandRunner func(ctx context.Context, command string, args ...string) ([]byte, error)

type nftRulesetMonitor struct {
	mu      sync.Mutex
	command string
	timeout time.Duration
	runner  commandRunner

	lastHash [sha256.Size]byte
	haveHash bool
}

func newNFTRulesetMonitor(command string, timeout time.Duration) *nftRulesetMonitor {
	return &nftRulesetMonitor{
		command: command,
		timeout: timeout,
		runner:  runCommand,
	}
}

func (m *nftRulesetMonitor) check(ctx context.Context, logger *slog.Logger) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ruleset, err := m.listRuleset(ctx)
	if err != nil {
		return err
	}

	normalized := normalizeRuleset(ruleset)
	hash := sha256.Sum256(normalized)
	if m.haveHash && bytes.Equal(hash[:], m.lastHash[:]) {
		return nil
	}

	m.lastHash = hash
	m.haveHash = true

	if logger != nil {
		logger.Info("nft ruleset changed",
			"sha256", hex.EncodeToString(hash[:]),
			"bytes", len(ruleset),
			"normalized_bytes", len(normalized),
		)
	}

	return nil
}

func (m *nftRulesetMonitor) snapshot(ctx context.Context, logger *slog.Logger, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ruleset, err := m.listRuleset(ctx)
	if err != nil {
		return err
	}

	normalized := normalizeRuleset(ruleset)
	hash := sha256.Sum256(normalized)
	sha := hex.EncodeToString(hash[:])
	text := strings.TrimSpace(string(ruleset))

	m.lastHash = hash
	m.haveHash = true

	if logger == nil {
		return nil
	}

	chunks := 0
	var chunkList []string
	if text != "" {
		chunkList = chunkString(text, nftRulesetChunkBytes)
		chunks = len(chunkList)
	}

	logger.Info("nft ruleset snapshot",
		"reason", reason,
		"sha256", sha,
		"bytes", len(ruleset),
		"normalized_bytes", len(normalized),
		"chunks", chunks,
	)

	if text == "" {
		return nil
	}

	for i, chunk := range chunkList {
		logger.Debug("nft ruleset snapshot chunk",
			"reason", reason,
			"sha256", sha,
			"bytes", len(ruleset),
			"normalized_bytes", len(normalized),
			"chunk", i+1,
			"chunks", chunks,
			"ruleset", chunk,
		)
	}

	return nil
}

func (m *nftRulesetMonitor) listRuleset(ctx context.Context) ([]byte, error) {
	commandCtx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()

	output, err := m.runner(commandCtx, m.command, "-a", "-s", "list", "ruleset")
	if err != nil {
		return nil, fmt.Errorf("list nft ruleset: %w", err)
	}

	return output, nil
}

var nftCounterPattern = regexp.MustCompile(`(?m)\bcounter(?:\s+packets\s+[0-9]+\s+bytes\s+[0-9]+)?`)

func normalizeRuleset(ruleset []byte) []byte {
	trimmed := bytes.TrimSpace(ruleset)

	return nftCounterPattern.ReplaceAll(trimmed, []byte("counter"))
}

func chunkString(value string, chunkBytes int) []string {
	if chunkBytes <= 0 || len(value) <= chunkBytes {
		return []string{value}
	}

	chunks := make([]string, 0, len(value)/chunkBytes+1)
	for len(value) > chunkBytes {
		chunks = append(chunks, value[:chunkBytes])
		value = value[chunkBytes:]
	}
	if value != "" {
		chunks = append(chunks, value)
	}

	return chunks
}

func runCommand(ctx context.Context, command string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, command, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return output, &commandOutputError{
			err:    err,
			output: strings.TrimSpace(string(output)),
		}
	}

	return output, nil
}

type commandOutputError struct {
	err    error
	output string
}

func (e *commandOutputError) Error() string {
	if e.output == "" {
		return e.err.Error()
	}

	return fmt.Sprintf("%s: %s", e.err.Error(), e.output)
}

func (e *commandOutputError) Unwrap() error {
	return e.err
}

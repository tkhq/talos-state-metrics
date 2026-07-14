package networkwatcher

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

const defaultProbeTimeout = 2 * time.Second

type ProbeTarget struct {
	Name    string
	Kind    string
	Address string
	Query   string
	Timeout time.Duration
}

func ParseProbeTargets(value string, timeout time.Duration) ([]ProbeTarget, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parts := strings.Split(value, ",")
	targets := make([]ProbeTarget, 0, len(parts))
	for _, part := range parts {
		target, err := parseProbeTarget(part, timeout)
		if err != nil {
			return nil, err
		}

		targets = append(targets, target)
	}

	return targets, nil
}

func parseProbeTarget(value string, timeout time.Duration) (ProbeTarget, error) {
	name, rawURL, ok := strings.Cut(strings.TrimSpace(value), "=")
	if !ok {
		return ProbeTarget{}, fmt.Errorf("parse probe target %q: expected name=scheme://address[/query]", value)
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return ProbeTarget{}, fmt.Errorf("parse probe target %q: missing name", value)
	}

	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ProbeTarget{}, fmt.Errorf("parse probe target %q: %w", value, err)
	}
	if parsed.Scheme == "" {
		return ProbeTarget{}, fmt.Errorf("parse probe target %q: missing scheme", value)
	}
	if parsed.Host == "" {
		return ProbeTarget{}, fmt.Errorf("parse probe target %q: missing address", value)
	}

	target := ProbeTarget{
		Name:    name,
		Kind:    strings.ToLower(parsed.Scheme),
		Address: parsed.Host,
		Timeout: timeout,
	}
	switch target.Kind {
	case "tcp":
	case "dns":
		target.Query = strings.TrimPrefix(parsed.Path, "/")
	default:
		return ProbeTarget{}, fmt.Errorf("parse probe target %q: unsupported scheme %q", value, parsed.Scheme)
	}

	return target, nil
}

type probeState struct {
	lastOK bool
	seen   bool
}

func (w *Watcher) runProbes(ctx context.Context, nftMonitor *nftRulesetMonitor) {
	states := make(map[string]probeState, len(w.ProbeTargets))
	ticker := time.NewTicker(w.probeInterval())
	defer ticker.Stop()

	var failing bool
	var lastFailureSnapshot time.Time

	w.info("network probe watcher started", "targets", len(w.ProbeTargets), "interval", w.probeInterval())
	w.runProbeRound(ctx, states, nftMonitor, &failing, &lastFailureSnapshot)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.runProbeRound(ctx, states, nftMonitor, &failing, &lastFailureSnapshot)
		}
	}
}

func (w *Watcher) runProbeRound(
	ctx context.Context,
	states map[string]probeState,
	nftMonitor *nftRulesetMonitor,
	failing *bool,
	lastFailureSnapshot *time.Time,
) {
	roundFailing := false

	for _, target := range w.ProbeTargets {
		result := runProbe(ctx, target)
		if !result.OK {
			roundFailing = true
		}

		state := states[target.Name]
		changed := !state.seen || state.lastOK != result.OK
		if changed || !result.OK {
			args := []any{
				"target", target.Name,
				"kind", target.Kind,
				"address", target.Address,
				"ok", result.OK,
				"duration", result.Duration,
			}
			if result.Error != "" {
				args = append(args, "err", result.Error)
			}
			if target.Query != "" {
				args = append(args, "query", target.Query)
			}

			if result.OK && state.seen {
				w.info("network probe recovered", args...)
			} else if result.OK {
				w.info("network probe succeeded", args...)
			} else {
				w.warn("network probe failed", args...)
			}
		}

		states[target.Name] = probeState{
			lastOK: result.OK,
			seen:   true,
		}
	}

	now := time.Now().UTC()
	switch {
	case roundFailing && !*failing:
		w.snapshotNFTRuleset(ctx, nftMonitor, "probe_failure")
		*lastFailureSnapshot = now
	case roundFailing && now.Sub(*lastFailureSnapshot) >= w.failureSnapshotInterval():
		w.snapshotNFTRuleset(ctx, nftMonitor, "probe_still_failing")
		*lastFailureSnapshot = now
	case !roundFailing && *failing:
		w.snapshotNFTRuleset(ctx, nftMonitor, "probe_recovered")
	}

	*failing = roundFailing
}

type ProbeResult struct {
	OK       bool
	Duration time.Duration
	Error    string
}

func runProbe(ctx context.Context, target ProbeTarget) ProbeResult {
	start := time.Now()
	timeout := target.Timeout
	if timeout <= 0 {
		timeout = defaultProbeTimeout
	}

	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var err error
	switch strings.ToLower(target.Kind) {
	case "tcp":
		err = probeTCP(probeCtx, target.Address)
	case "dns":
		err = probeDNS(probeCtx, target.Address, target.Query)
	default:
		err = fmt.Errorf("unsupported probe kind %q", target.Kind)
	}

	result := ProbeResult{
		OK:       err == nil,
		Duration: time.Since(start),
	}
	if err != nil {
		result.Error = err.Error()
	}

	return result
}

func probeTCP(ctx context.Context, address string) error {
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}

	return conn.Close()
}

func probeDNS(ctx context.Context, address, query string) error {
	if query == "" {
		query = "kubernetes.default.svc.cluster.local"
	}

	resolver := net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			dialer := net.Dialer{}

			return dialer.DialContext(ctx, "udp", address)
		},
	}

	_, err := resolver.LookupHost(ctx, query)

	return err
}

package networkwatcher

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	defaultNFTRulesetInterval      = time.Minute
	defaultNFTCommandTimeout       = 10 * time.Second
	defaultNetlinkReceiveDeadline  = time.Second
	defaultProbeInterval           = 10 * time.Second
	defaultFailureSnapshotInterval = 30 * time.Second
	defaultMinBackoff              = time.Second
	defaultMaxBackoff              = 30 * time.Second
)

type Watcher struct {
	RouteNetlinkEnabled     bool
	NFTRulesetEnabled       bool
	Logger                  *slog.Logger
	NFTCommand              string
	NFTRulesetInterval      time.Duration
	NFTCommandTimeout       time.Duration
	NetlinkReceiveDeadline  time.Duration
	ProbeInterval           time.Duration
	FailureSnapshotInterval time.Duration
	ProbeTargets            []ProbeTarget
	MinBackoff              time.Duration
	MaxBackoff              time.Duration
}

func (w *Watcher) Run(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)
	var nftMonitor *nftRulesetMonitor

	if w.RouteNetlinkEnabled {
		group.Go(func() error {
			w.runRouteNetlink(ctx)
			return nil
		})
	}

	if w.NFTRulesetEnabled {
		nftMonitor = newNFTRulesetMonitor(w.nftCommand(), w.nftCommandTimeout())
		group.Go(func() error {
			w.runNFTRuleset(ctx, nftMonitor)
			return nil
		})
	}

	if w.NFTRulesetEnabled && len(w.ProbeTargets) > 0 {
		group.Go(func() error {
			w.runProbes(ctx, nftMonitor)
			return nil
		})
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("run network collection: %w", err)
	}

	return nil
}

func (w *Watcher) runRouteNetlink(ctx context.Context) {
	backoff := w.minBackoff()

	for ctx.Err() == nil {
		if err := w.watchRouteNetlink(ctx); err != nil && ctx.Err() == nil {
			w.warn("network netlink watch failed", "err", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}

		backoff = nextBackoff(backoff, w.maxBackoff())
	}
}

func (w *Watcher) runNFTRuleset(ctx context.Context, monitor *nftRulesetMonitor) {
	if err := monitor.snapshot(ctx, w.Logger, "startup"); err != nil && ctx.Err() == nil {
		w.warn("nft ruleset snapshot failed", "reason", "startup", "err", err)
	}

	if err := monitor.check(ctx, w.Logger); err != nil && ctx.Err() == nil {
		w.warn("nft ruleset collection failed", "err", err)
	}

	ticker := time.NewTicker(w.nftRulesetInterval())
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := monitor.check(ctx, w.Logger); err != nil && ctx.Err() == nil {
				w.warn("nft ruleset collection failed", "err", err)
			}
		}
	}
}

func (w *Watcher) snapshotNFTRuleset(ctx context.Context, monitor *nftRulesetMonitor, reason string) {
	if err := monitor.snapshot(ctx, w.Logger, reason); err != nil && ctx.Err() == nil {
		w.warn("nft ruleset snapshot failed", "reason", reason, "err", err)
	}
}

func (w *Watcher) warn(message string, args ...any) {
	if w.Logger == nil {
		return
	}

	w.Logger.Warn(message, args...)
}

func (w *Watcher) info(message string, args ...any) {
	if w.Logger == nil {
		return
	}

	w.Logger.Info(message, args...)
}

func (w *Watcher) nftCommand() string {
	if w.NFTCommand != "" {
		return w.NFTCommand
	}

	return "nft"
}

func (w *Watcher) nftRulesetInterval() time.Duration {
	if w.NFTRulesetInterval > 0 {
		return w.NFTRulesetInterval
	}

	return defaultNFTRulesetInterval
}

func (w *Watcher) nftCommandTimeout() time.Duration {
	if w.NFTCommandTimeout > 0 {
		return w.NFTCommandTimeout
	}

	return defaultNFTCommandTimeout
}

func (w *Watcher) netlinkReceiveDeadline() time.Duration {
	if w.NetlinkReceiveDeadline > 0 {
		return w.NetlinkReceiveDeadline
	}

	return defaultNetlinkReceiveDeadline
}

func (w *Watcher) probeInterval() time.Duration {
	if w.ProbeInterval > 0 {
		return w.ProbeInterval
	}

	return defaultProbeInterval
}

func (w *Watcher) failureSnapshotInterval() time.Duration {
	if w.FailureSnapshotInterval > 0 {
		return w.FailureSnapshotInterval
	}

	return defaultFailureSnapshotInterval
}

func (w *Watcher) minBackoff() time.Duration {
	if w.MinBackoff > 0 {
		return w.MinBackoff
	}

	return defaultMinBackoff
}

func (w *Watcher) maxBackoff() time.Duration {
	if w.MaxBackoff > 0 {
		return w.MaxBackoff
	}

	return defaultMaxBackoff
}

func nextBackoff(current, max time.Duration) time.Duration {
	next := current * 2
	if next > max {
		return max
	}

	return next
}

func isTimeout(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout()
	}

	var timeout interface {
		Timeout() bool
	}
	if errors.As(err, &timeout) {
		return timeout.Timeout()
	}

	return false
}

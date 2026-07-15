package config

import (
	"testing"
	"time"
)

func TestFromEnvDefaultsNetworkCollectorsDisabled(t *testing.T) {
	clearNetworkEnv(t)

	cfg := FromEnv()

	if cfg.NetworkNetlinkEnabled {
		t.Fatalf("network netlink collection should be disabled by default")
	}
	if cfg.NetworkNFTEnabled {
		t.Fatalf("network nft collection should be disabled by default")
	}
	if cfg.NetworkNFTRulesetInterval != time.Minute {
		t.Fatalf("expected default nft ruleset interval to be 1m, got %s", cfg.NetworkNFTRulesetInterval)
	}
	if cfg.NetworkNFTCommand != "nft" {
		t.Fatalf("expected default nft command to be nft, got %q", cfg.NetworkNFTCommand)
	}
	if cfg.NetworkNFTCommandTimeout != 10*time.Second {
		t.Fatalf("expected default nft command timeout to be 10s, got %s", cfg.NetworkNFTCommandTimeout)
	}
	if cfg.NetworkNetlinkReceiveDeadline != time.Second {
		t.Fatalf("expected default netlink receive deadline to be 1s, got %s", cfg.NetworkNetlinkReceiveDeadline)
	}
	if cfg.NetworkProbeTargets != "" {
		t.Fatalf("expected default probe targets to be empty, got %q", cfg.NetworkProbeTargets)
	}
	if cfg.NetworkProbeInterval != 10*time.Second {
		t.Fatalf("expected default probe interval to be 10s, got %s", cfg.NetworkProbeInterval)
	}
	if cfg.NetworkProbeTimeout != 2*time.Second {
		t.Fatalf("expected default probe timeout to be 2s, got %s", cfg.NetworkProbeTimeout)
	}
	if cfg.NetworkFailureSnapshotInterval != 30*time.Second {
		t.Fatalf("expected default failure snapshot interval to be 30s, got %s", cfg.NetworkFailureSnapshotInterval)
	}
}

func TestFromEnvNetworkCollection(t *testing.T) {
	t.Setenv("NETWORK_NETLINK_ENABLED", "true")
	t.Setenv("NETWORK_NFT_ENABLED", "true")
	t.Setenv("NETWORK_NFT_RULESET_INTERVAL_SECONDS", "7")
	t.Setenv("NETWORK_NFT_COMMAND", "/host/usr/sbin/nft")
	t.Setenv("NETWORK_NFT_COMMAND_TIMEOUT_SECONDS", "3")
	t.Setenv("NETWORK_NETLINK_RECEIVE_DEADLINE_SECONDS", "2")
	t.Setenv("NETWORK_PROBE_TARGETS", "api=tcp://10.129.128.1:443")
	t.Setenv("NETWORK_PROBE_INTERVAL_SECONDS", "11")
	t.Setenv("NETWORK_PROBE_TIMEOUT_SECONDS", "4")
	t.Setenv("NETWORK_FAILURE_SNAPSHOT_INTERVAL_SECONDS", "31")

	cfg := FromEnv()

	if !cfg.NetworkNetlinkEnabled {
		t.Fatalf("network netlink collection should be enabled")
	}
	if !cfg.NetworkNFTEnabled {
		t.Fatalf("network nft collection should be enabled")
	}
	if cfg.NetworkNFTRulesetInterval != 7*time.Second {
		t.Fatalf("expected nft ruleset interval from env, got %s", cfg.NetworkNFTRulesetInterval)
	}
	if cfg.NetworkNFTCommand != "/host/usr/sbin/nft" {
		t.Fatalf("expected nft command from env, got %q", cfg.NetworkNFTCommand)
	}
	if cfg.NetworkNFTCommandTimeout != 3*time.Second {
		t.Fatalf("expected nft command timeout from env, got %s", cfg.NetworkNFTCommandTimeout)
	}
	if cfg.NetworkNetlinkReceiveDeadline != 2*time.Second {
		t.Fatalf("expected netlink receive deadline from env, got %s", cfg.NetworkNetlinkReceiveDeadline)
	}
	if cfg.NetworkProbeTargets != "api=tcp://10.129.128.1:443" {
		t.Fatalf("expected probe targets from env, got %q", cfg.NetworkProbeTargets)
	}
	if cfg.NetworkProbeInterval != 11*time.Second {
		t.Fatalf("expected probe interval from env, got %s", cfg.NetworkProbeInterval)
	}
	if cfg.NetworkProbeTimeout != 4*time.Second {
		t.Fatalf("expected probe timeout from env, got %s", cfg.NetworkProbeTimeout)
	}
	if cfg.NetworkFailureSnapshotInterval != 31*time.Second {
		t.Fatalf("expected failure snapshot interval from env, got %s", cfg.NetworkFailureSnapshotInterval)
	}
}

func clearNetworkEnv(t *testing.T) {
	t.Helper()

	t.Setenv("NETWORK_NETLINK_ENABLED", "")
	t.Setenv("NETWORK_NFT_ENABLED", "")
	t.Setenv("NETWORK_NFT_RULESET_INTERVAL_SECONDS", "")
	t.Setenv("NETWORK_NFT_COMMAND", "")
	t.Setenv("NETWORK_NFT_COMMAND_TIMEOUT_SECONDS", "")
	t.Setenv("NETWORK_NETLINK_RECEIVE_DEADLINE_SECONDS", "")
	t.Setenv("NETWORK_PROBE_TARGETS", "")
	t.Setenv("NETWORK_PROBE_INTERVAL_SECONDS", "")
	t.Setenv("NETWORK_PROBE_TIMEOUT_SECONDS", "")
	t.Setenv("NETWORK_FAILURE_SNAPSHOT_INTERVAL_SECONDS", "")
}

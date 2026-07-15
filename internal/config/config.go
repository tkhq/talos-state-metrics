package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ListenAddr                     string
	TalosEndpoint                  string
	TalosConfigPath                string
	FullSyncInterval               time.Duration
	ShutdownTimeout                time.Duration
	MinBackoff                     time.Duration
	MaxBackoff                     time.Duration
	NetworkNetlinkEnabled          bool
	NetworkNFTEnabled              bool
	NetworkNFTRulesetInterval      time.Duration
	NetworkNFTCommand              string
	NetworkNFTCommandTimeout       time.Duration
	NetworkNetlinkReceiveDeadline  time.Duration
	NetworkProbeTargets            string
	NetworkProbeInterval           time.Duration
	NetworkProbeTimeout            time.Duration
	NetworkFailureSnapshotInterval time.Duration
}

func FromEnv() Config {
	return Config{
		ListenAddr:                     env("LISTEN_ADDR", ":8080"),
		TalosEndpoint:                  env("TALOS_ENDPOINT", "127.0.0.1"),
		TalosConfigPath:                env("TALOS_CONFIG", "/var/run/secrets/talos.dev/config"),
		FullSyncInterval:               durationEnv("FULL_SYNC_INTERVAL_SECONDS", 15*time.Minute),
		ShutdownTimeout:                durationEnv("SHUTDOWN_TIMEOUT_SECONDS", 30*time.Second),
		MinBackoff:                     durationEnv("WATCH_MIN_BACKOFF_SECONDS", time.Second),
		MaxBackoff:                     durationEnv("WATCH_MAX_BACKOFF_SECONDS", 30*time.Second),
		NetworkNetlinkEnabled:          boolEnv("NETWORK_NETLINK_ENABLED", false),
		NetworkNFTEnabled:              boolEnv("NETWORK_NFT_ENABLED", false),
		NetworkNFTRulesetInterval:      durationEnv("NETWORK_NFT_RULESET_INTERVAL_SECONDS", time.Minute),
		NetworkNFTCommand:              env("NETWORK_NFT_COMMAND", "nft"),
		NetworkNFTCommandTimeout:       durationEnv("NETWORK_NFT_COMMAND_TIMEOUT_SECONDS", 10*time.Second),
		NetworkNetlinkReceiveDeadline:  durationEnv("NETWORK_NETLINK_RECEIVE_DEADLINE_SECONDS", time.Second),
		NetworkProbeTargets:            env("NETWORK_PROBE_TARGETS", ""),
		NetworkProbeInterval:           durationEnv("NETWORK_PROBE_INTERVAL_SECONDS", 10*time.Second),
		NetworkProbeTimeout:            durationEnv("NETWORK_PROBE_TIMEOUT_SECONDS", 2*time.Second),
		NetworkFailureSnapshotInterval: durationEnv("NETWORK_FAILURE_SNAPSHOT_INTERVAL_SECONDS", 30*time.Second),
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func durationEnv(name string, fallback time.Duration) time.Duration {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}

func boolEnv(name string, fallback bool) bool {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

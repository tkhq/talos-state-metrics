# talos-state-metrics

`talos-state-metrics` is an initial Go Prometheus exporter for Talos node state. It is intended to run as a Kubernetes DaemonSet with one pod on each Talos node and expose local-node metrics from the Talos API.

Status: initial implementation. The HTTP server, snapshot model, Talos KubeSpan watch integration, metrics rendering, readiness behavior, tests, and Kubernetes examples are present.

At startup, the exporter loads the current full peer set from the Talos watch bootstrap before serving ready. It also performs a periodic full peer resync on a long interval so missed deletes or other watch drift are repaired by replacing the in-memory peer set with a fresh list from Talos.

## Metrics

- `talos_kubespan_peer_count`: gauge with the number of peers in the local snapshot.
- `talos_kubespan_peer_last_handshake_seconds{peer_id="<talos-resource-id>",peer_label="<talos-label>"}`: gauge with the peer's last handshake Unix timestamp. `peer_label` is omitted when Talos does not expose one. Peers without a last handshake timestamp are omitted.
- `talos_state_metrics_watch_connected`: gauge set to `1` while the Talos watch is connected and `0` otherwise.
- `talos_state_metrics_last_event_timestamp_seconds`: gauge with the latest watch event or connection state timestamp.

Labels are intentionally conservative in v0: no endpoint or redundant node label. The handshake series always uses `peer_id` from the Talos peer status resource ID and adds `peer_label` when Talos exposes a human-readable label.
Kubernetes node identity should be attached at scrape time from target metadata such as the pod's node name rather than emitted as an exporter metric label.

## Authentication

The DaemonSet provisions client credentials through the [Talos `ServiceAccount` CRD (`talos.dev/v1alpha1`)](https://github.com/tkhq/gitops/blob/main/apps/talos-crds/talos-service-account-crd.yaml) with the role `os:reader`. The in-cluster Talos controller watches that resource and issues a Kubernetes Secret containing a complete talosconfig, which the DaemonSet mounts at `/var/run/secrets/talos.dev/config`. Certificates are rotated by Talos; no operator action is required after the initial manifest is applied.


## Local Run

```bash
go test ./...
go run ./cmd/talos-state-metrics
```

Useful environment variables:

- `LISTEN_ADDR`: HTTP listen address, default `:8080`.
- `TALOS_ENDPOINT`: local Talos API endpoint, default `127.0.0.1`.
- `TALOS_CONFIG`: mounted Talos client config path, default `/var/run/secrets/talos.dev/config`.
- `FULL_SYNC_INTERVAL_SECONDS`: full peer resync interval, default `900`.
- `WATCH_MIN_BACKOFF_SECONDS`: reconnect backoff floor, default `1`.
- `WATCH_MAX_BACKOFF_SECONDS`: reconnect backoff ceiling, default `30`.
- `NETWORK_NETLINK_ENABLED`: enable route-netlink diagnostic collection, default `false`.
- `NETWORK_NFT_ENABLED`: enable nft ruleset diagnostic collection, default `false`.
- `NETWORK_NFT_RULESET_INTERVAL_SECONDS`: nft ruleset polling interval when nft collection is enabled, default `60`.
- `NETWORK_NFT_COMMAND`: command path used to list nft rulesets, default `nft`.
- `NETWORK_NFT_COMMAND_TIMEOUT_SECONDS`: nft command timeout, default `10`.
- `NETWORK_NETLINK_RECEIVE_DEADLINE_SECONDS`: route-netlink receive deadline used to check shutdown when netlink collection is enabled, default `1`.
- `NETWORK_PROBE_TARGETS`: comma-separated active network probes for nft failure snapshots, default empty. Used only when nft collection is enabled. Format: `name=tcp://host:port` or `name=dns://server:port/query.name`.
- `NETWORK_PROBE_INTERVAL_SECONDS`: active probe interval when nft collection is enabled, default `10`.
- `NETWORK_PROBE_TIMEOUT_SECONDS`: per-probe timeout when nft collection is enabled, default `2`.
- `NETWORK_FAILURE_SNAPSHOT_INTERVAL_SECONDS`: minimum interval between nft ruleset snapshots while probes keep failing, default `30`.

When `NETWORK_NETLINK_ENABLED=true`, the exporter logs an initial route-netlink baseline for links, addresses, routes, rules, and neighbors, then watches route-netlink groups for decoded change events.

When `NETWORK_NFT_ENABLED=true`, the exporter runs stateless `nft -a -s list ruleset` on a timer, hashes normalized output, and logs hash changes without dumping the whole ruleset. Nft ruleset snapshot summaries are emitted at startup and when active probes first fail, continue failing, or recover; full snapshot chunks are logged only at debug level. The container image includes the `nft` binary, so the pod does not need a host-mounted userspace tool. The pod must run with `hostNetwork: true` to inspect the host network namespace and needs enough privilege to list nftables, typically `CAP_NET_ADMIN`.

Example probe targets:

```bash
NETWORK_PROBE_TARGETS=api=tcp://10.129.128.1:443,dns=dns://10.129.128.10:53/kubernetes.default.svc.cluster.local
```

## Design

See `docs/design.md` for the approved design, watch behavior, and testing approach.

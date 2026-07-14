package networkwatcher

import (
	"testing"
	"time"
)

func TestParseProbeTargets(t *testing.T) {
	targets, err := ParseProbeTargets("api=tcp://10.129.128.1:443,dns=dns://10.129.128.10:53/kubernetes.default.svc.cluster.local", 3*time.Second)
	if err != nil {
		t.Fatalf("parse probe targets failed: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("expected two targets, got %d", len(targets))
	}

	if targets[0].Name != "api" || targets[0].Kind != "tcp" || targets[0].Address != "10.129.128.1:443" {
		t.Fatalf("unexpected tcp target: %#v", targets[0])
	}
	if targets[0].Timeout != 3*time.Second {
		t.Fatalf("expected tcp timeout to be set, got %s", targets[0].Timeout)
	}

	if targets[1].Name != "dns" || targets[1].Kind != "dns" || targets[1].Address != "10.129.128.10:53" {
		t.Fatalf("unexpected dns target: %#v", targets[1])
	}
	if targets[1].Query != "kubernetes.default.svc.cluster.local" {
		t.Fatalf("unexpected dns query: %q", targets[1].Query)
	}
}

func TestParseProbeTargetsRejectsMalformedTarget(t *testing.T) {
	_, err := ParseProbeTargets("api", time.Second)
	if err == nil {
		t.Fatalf("expected malformed probe target to fail")
	}
}

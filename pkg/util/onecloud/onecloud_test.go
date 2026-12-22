package onecloud

import (
	"testing"

	"yunion.io/x/jsonutils"
)

func TestBuildServiceConfigUpdateParams(t *testing.T) {
	config := jsonutils.NewDict()
	config.Set("cors_hosts", jsonutils.NewString("example.com"))
	config.Set("ws_port", jsonutils.NewInt(8443))

	// first update: no current config
	params, changed := buildServiceConfigUpdateParams(config, nil)
	if params == nil {
		t.Fatalf("expected update params")
	}
	if len(changed) != 2 {
		t.Fatalf("changed = %v, want 2 keys", changed)
	}
	action, err := params.GetString("action")
	if err != nil || action != "update" {
		t.Fatalf("action = %q, err = %v, want update", action, err)
	}
	corsHosts, err := params.GetString("config", "default", "cors_hosts")
	if err != nil || corsHosts != "example.com" {
		t.Fatalf("cors_hosts = %q, err = %v", corsHosts, err)
	}
	wsPort, err := params.Int("config", "default", "ws_port")
	if err != nil || wsPort != 8443 {
		t.Fatalf("ws_port = %d, err = %v", wsPort, err)
	}

	// second update: values are unchanged
	current := jsonutils.NewDict()
	current.Set("cors_hosts", jsonutils.NewString("example.com"))
	current.Set("ws_port", jsonutils.NewInt(8443))
	params, changed = buildServiceConfigUpdateParams(config, current)
	if params != nil || len(changed) != 0 {
		t.Fatalf("expected no update, params = %v, changed = %v", params, changed)
	}

	// a value which differs from the operator's is kept as is: the operator
	// seeds each option once, afterwards the value is managed by the user
	// (e.g. through climc service-config-edit) and must not be reset
	current.Set("ws_port", jsonutils.NewInt(8444))
	params, changed = buildServiceConfigUpdateParams(config, current)
	if params != nil || len(changed) != 0 {
		t.Fatalf("expected no update, params = %v, changed = %v", params, changed)
	}

	// only the missing key is seeded, the existing one is kept
	current.Remove("ws_port")
	params, changed = buildServiceConfigUpdateParams(config, current)
	if params == nil || len(changed) != 1 || changed[0] != "ws_port" {
		t.Fatalf("expected only ws_port update, changed = %v", changed)
	}
	if v, err := params.Int("config", "default", "ws_port"); err != nil || v != 8443 {
		t.Fatalf("ws_port = %d, err = %v", v, err)
	}
	if params.Contains("config", "default", "cors_hosts") {
		t.Fatalf("cors_hosts should not be in update params")
	}
}

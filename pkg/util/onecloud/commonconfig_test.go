package onecloud

// Tests for the common service config seeding performed by keystone's
// SystemInit (keystoneComponent.SystemInit -> doSyncCommonConfigure):
//
//	onecloud.EnsureService(s, "common", "common")
//	onecloud.SyncServiceConfig(s, map[string]string{"api_server": url}, "common")
//
// SyncServiceConfig only adds the keys which are missing from the current
// config, so it seeds api_server on a fresh install and is immune to a
// service upload which already seeded the common config without api_server.
//
// A fake keystone v3 server stands in for the identity API so the whole
// seed path can be exercised without a cluster:
//
//	POST /v3/services               CreateService (EnsureService)
//	GET  /v3/services/{id}          service lookup (IsResourceExists)
//	GET  /v3/services/{id}/config   GetSpecific config (SyncServiceConfig)
//	POST /v3/services/{id}/config   PerformAction "config" (SyncServiceConfig
//	                                and the service-side OptionManager Upload)
//
// keystone's SystemInit runs inside keystone's Sync (syncPhase), before the
// other components are created, so the seed happens before any service starts.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"yunion.io/x/jsonutils"

	"yunion.io/x/onecloud/pkg/mcclient"
	"yunion.io/x/onecloud/pkg/mcclient/modules/identity"
)

type fakeKeystone struct {
	mu       sync.Mutex
	services map[string]map[string]interface{}
	configs  map[string]map[string]interface{}
	writes   []map[string]interface{} // config.default payload of every PerformAction
}

func newFakeKeystone(t *testing.T) (*fakeKeystone, *mcclient.ClientSession) {
	t.Helper()
	fk := &fakeKeystone{
		services: map[string]map[string]interface{}{},
		configs:  map[string]map[string]interface{}{},
	}
	srv := httptest.NewServer(fk.handler())
	t.Cleanup(srv.Close)

	cli := mcclient.NewClient(srv.URL+"/v3", 30, false, true, "", "")
	token := &mcclient.TokenCredentialV3{Id: "fake-token"}
	s := cli.NewSession(context.Background(), "region0", "", "internal", token)
	s.SetServiceUrl("identity", srv.URL+"/v3")
	return fk, s
}

func (fk *fakeKeystone) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v3/services", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// List: the GetByName fallback of manager.Get (GET by id 404s
			// first). Filter by the name query parameter.
			name := r.URL.Query().Get("name")
			fk.mu.Lock()
			svcs := []interface{}{}
			for _, svc := range fk.services {
				if name == "" || svc["name"] == name {
					svcs = append(svcs, svc)
				}
			}
			fk.mu.Unlock()
			writeJSON(w, map[string]interface{}{"services": svcs})
			return
		}
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, errorBody("method not allowed"))
			return
		}
		svc := unwrapKey(readBodyJSON(r), "service")
		name, _ := svc["name"].(string)
		svcType, _ := svc["type"].(string)
		fk.mu.Lock()
		fk.services[name] = map[string]interface{}{
			"id": name, "name": name, "type": svcType, "enabled": true,
		}
		fk.mu.Unlock()
		writeJSON(w, map[string]interface{}{"service": fk.services[name]})
	})
	mux.HandleFunc("/v3/services/", func(w http.ResponseWriter, r *http.Request) {
		// /v3/services/{id} or /v3/services/{id}/config
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) < 3 {
			writeJSONStatus(w, http.StatusNotFound, errorBody("not found"))
			return
		}
		id := parts[2]
		isConfig := len(parts) == 4 && parts[3] == "config"

		fk.mu.Lock()
		svc, exists := fk.services[id]
		if !exists {
			fk.mu.Unlock()
			writeJSONStatus(w, http.StatusNotFound, errorBody("Service not found"))
			return
		}
		if !isConfig {
			fk.mu.Unlock()
			writeJSON(w, map[string]interface{}{"service": svc})
			return
		}
		if r.Method == http.MethodGet {
			cfg := fk.configs[id]
			fk.mu.Unlock()
			if cfg == nil {
				cfg = map[string]interface{}{}
			}
			// The dispatcher wraps the specific-method result under the
			// resource keyword: sendJSON(result, manager.Keyword()).
			writeJSON(w, map[string]interface{}{
				"service": map[string]interface{}{
					"config": map[string]interface{}{"default": cfg},
				},
			})
			return
		}
		// POST config: PerformAction "config" (update action merges keys).
		fk.mu.Unlock()
		params := unwrapKey(readBodyJSON(r), "service")
		conf, _ := params["config"].(map[string]interface{})
		def, _ := conf["default"].(map[string]interface{})
		fk.mu.Lock()
		if fk.configs[id] == nil {
			fk.configs[id] = map[string]interface{}{}
		}
		for k, v := range def {
			fk.configs[id][k] = v
		}
		fk.writes = append(fk.writes, def)
		merged := fk.configs[id]
		fk.mu.Unlock()
		writeJSON(w, map[string]interface{}{
			"service": map[string]interface{}{
				"config": map[string]interface{}{"default": merged},
			},
		})
	})
	return mux
}

func (fk *fakeKeystone) config(t *testing.T, service string) map[string]interface{} {
	t.Helper()
	fk.mu.Lock()
	defer fk.mu.Unlock()
	return fk.configs[service]
}

func (fk *fakeKeystone) writeCount(t *testing.T) int {
	t.Helper()
	fk.mu.Lock()
	defer fk.mu.Unlock()
	return len(fk.writes)
}

func readBodyJSON(r *http.Request) map[string]interface{} {
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	m := map[string]interface{}{}
	_ = json.Unmarshal(b, &m)
	return m
}

func unwrapKey(body map[string]interface{}, key string) map[string]interface{} {
	if v, ok := body[key].(map[string]interface{}); ok {
		return v
	}
	return body
}

func errorBody(msg string) map[string]interface{} {
	return map[string]interface{}{
		"error": map[string]interface{}{"message": msg},
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	writeJSONStatus(w, http.StatusOK, v)
}

func writeJSONStatus(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// TestFakeKeystoneSyncServiceConfigSeedsOnce pins the seed path keystone's
// SystemInit relies on: EnsureService creates the common service record,
// SyncServiceConfig seeds the missing api_server, and a second call with a
// different value does not overwrite it (SyncServiceConfig only adds keys
// which are missing from the current config).
func TestFakeKeystoneSyncServiceConfigSeedsOnce(t *testing.T) {
	fk, s := newFakeKeystone(t)

	if _, err := EnsureService(s, "common", "common"); err != nil {
		t.Fatalf("ensure common service: %v", err)
	}
	fk.mu.Lock()
	_, created := fk.services["common"]
	fk.mu.Unlock()
	if !created {
		t.Fatalf("common service record was not created")
	}
	// idempotent: the record exists now
	if _, err := EnsureService(s, "common", "common"); err != nil {
		t.Fatalf("ensure common service (2nd): %v", err)
	}

	if _, err := SyncServiceConfig(s, map[string]string{
		"api_server": "https://lb.example.com",
		"time_zone":  "Asia/Shanghai",
	}, "common"); err != nil {
		t.Fatalf("sync common config: %v", err)
	}
	cfg := fk.config(t, "common")
	if cfg["api_server"] != "https://lb.example.com" {
		t.Errorf("seeded api_server = %v, want https://lb.example.com", cfg["api_server"])
	}
	if cfg["time_zone"] != "Asia/Shanghai" {
		t.Errorf("seeded time_zone = %v", cfg["time_zone"])
	}

	// A later reconcile: api_server already exists, so SyncServiceConfig must
	// not overwrite it with a different value.
	if _, err := SyncServiceConfig(s, map[string]string{
		"api_server": "https://other.example.com",
	}, "common"); err != nil {
		t.Fatalf("sync common config (2nd): %v", err)
	}
	cfg = fk.config(t, "common")
	if cfg["api_server"] != "https://lb.example.com" {
		t.Errorf("api_server should not be overwritten by the 2nd sync, got %v", cfg["api_server"])
	}
}

// TestFakeKeystoneSyncServiceConfigAddsApiServerAfterUpload pins why
// SyncServiceConfig (add missing keys) is used instead of a
// seed-only-when-empty approach: a service whose own service config is
// non-empty uploads its merged options (OptionManager Upload -> PerformAction
// "config"). Its options carry no api_server -- the operator sets no whitelist
// key and jsonutils.Marshal drops the empty value -- so the whitelist-filtered
// common config it seeds has no api_server. SyncServiceConfig then adds the
// missing api_server on top, so the upload cannot block the seed.
func TestFakeKeystoneSyncServiceConfigAddsApiServerAfterUpload(t *testing.T) {
	fk, s := newFakeKeystone(t)

	if _, err := EnsureService(s, "common", "common"); err != nil {
		t.Fatalf("ensure common service: %v", err)
	}

	// Simulate the service upload: the same PerformAction call the service
	// side mcclientServiceConfigSession.Upload() makes, with the merged
	// options of a component which sets no api_server.
	uploaded := jsonutils.NewDict()
	uploaded.Add(jsonutils.NewString("Asia/Shanghai"), "time_zone")
	uploaded.Add(jsonutils.NewString("Cloudpods"), "platform_name")
	values, changed := buildServiceConfigUpdateParams(uploaded, nil)
	if len(changed) == 0 {
		t.Fatalf("upload params should carry changes")
	}
	if _, err := identity.ServicesV3.PerformAction(s, "common", "config", values); err != nil {
		t.Fatalf("service upload: %v", err)
	}
	cfg := fk.config(t, "common")
	if _, ok := cfg["api_server"]; ok {
		t.Fatalf("the service upload should not seed api_server")
	}

	// keystone's SystemInit now syncs the common config: api_server is
	// missing, so SyncServiceConfig adds it on top of the uploaded keys.
	if _, err := SyncServiceConfig(s, map[string]string{
		"api_server": "https://lb.example.com",
	}, "common"); err != nil {
		t.Fatalf("sync common config: %v", err)
	}

	cfg = fk.config(t, "common")
	if cfg["api_server"] != "https://lb.example.com" {
		t.Errorf("api_server should be added by SyncServiceConfig, got %v (cfg %v)", cfg["api_server"], cfg)
	}
	if cfg["time_zone"] != "Asia/Shanghai" {
		t.Errorf("time_zone from the service upload should be kept, got %v", cfg["time_zone"])
	}
}

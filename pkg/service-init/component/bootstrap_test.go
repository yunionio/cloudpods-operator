package component

// Tests for the common (whitelist) options which fdcd4fca moved out of the
// component ConfigMaps and into the keystone common service config:
//
//   - SplitConfig keeps the whitelist keys (time_zone, platform_name, ...)
//     only in the `common` bucket, and FilterConfig (the ConfigMap writer)
//     drops them, so the local ConfigMap no longer carries them.
//   - The operator sets no whitelist key of its own: api_server is seeded
//     into the common config by keystone's SystemInit (SyncServiceConfig,
//     which only adds missing keys, with an empty-LoadBalancerEndpoint
//     check). The remaining common keys carry their default values.
//   - A service which starts before the seed loads no api_server from its
//     ConfigMap (webconsole log.Fatalf's on it) until the common config is
//     seeded -- keystone is synced first, so the seed happens before the
//     other components (and their services) are created.
//
// The tests below pin down each link of that chain.

import (
	"testing"

	"yunion.io/x/jsonutils"

	commonopts "yunion.io/x/onecloud/pkg/cloudcommon/options"
	wboptions "yunion.io/x/onecloud/pkg/webconsole/options"

	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	mgrconfig "yunion.io/x/onecloud-operator/pkg/manager/config"
)

func newBootstrapCluster() (*v1alpha1.OnecloudCluster, *v1alpha1.OnecloudClusterConfig) {
	oc := &v1alpha1.OnecloudCluster{}
	oc.Spec.Region = "region0"
	oc.Spec.Zone = "zone0"
	oc.Spec.LoadBalancerEndpoint = "lb.example.com"
	oc.Spec.ProductVersion = v1alpha1.ProductVersionFullStack
	oc.Spec.Keystone.BootstrapPassword = "secret-password"
	oc.Spec.RegionServer.DNSDomain = "example.com"
	cfg := mgrconfig.NewClusterConfig()
	return oc, cfg
}

// TestBootstrapWhitelistOptionsLeaveTheConfigMap pins the operator side of
// the move: the whitelist keys are dropped from the local ConfigMap by
// FilterConfig and kept only in the common bucket.
func TestBootstrapWhitelistOptionsLeaveTheConfigMap(t *testing.T) {
	oc, cfg := newBootstrapCluster()

	wopt, err := NewWebconsole().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get webconsole config: %v", err)
	}
	wlocal, wcommon, _ := SplitConfig(wopt)

	// The whitelist (common) options are kept only in the common bucket and
	// FilterConfig -- what the ConfigMap writer (newServiceConfigMap) stores
	// -- drops them.
	for _, k := range []string{
		"time_zone", "platform_name", "enable_quota_check", "ignore_nonrunning_guests",
		"metadata_server_ip4s", "metadata_server_ip6s",
	} {
		if wlocal.Contains(k) {
			t.Errorf("local config (ConfigMap) should not contain common option %q", k)
		}
		if !wcommon.Contains(k) {
			t.Errorf("common config should contain %q", k)
		}
	}
}

// TestBootstrapCommonOptionsAreAllDefaults pins down that the operator sets
// no common (whitelist) option of its own: SplitConfig's common bucket for
// the webconsole options carries every non-empty whitelist key, but they all
// equal their default values. The operator used to set api_server through the
// webconsole options; that is now dropped and api_server is seeded into the
// common config by keystone's SystemInit instead. SetServiceCommonOptions /
// SetServiceBaseOptions only touch BaseOptions and the auth fields, none of
// which are whitelist keys. So seeding the remaining common keys is a no-op:
// the services use the same option definitions and defaults.
func TestBootstrapCommonOptionsAreAllDefaults(t *testing.T) {
	oc, cfg := newBootstrapCluster()

	wopt, err := NewWebconsole().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get webconsole config: %v", err)
	}
	defaults, ok := defaultConfig(wopt)
	if !ok {
		t.Fatalf("build default config for webconsole options")
	}
	_, common, _ := SplitConfig(wopt)

	nonDefault := []string{}
	for _, k := range common.SortedKeys() {
		v, err := common.Get(k)
		if err != nil {
			continue
		}
		dv, derr := defaults.Get(k)
		if derr != nil || !v.Equals(dv) {
			nonDefault = append(nonDefault, k)
		}
	}
	t.Logf("common bucket: %d keys %v, non-default: %v", common.Length(), common.SortedKeys(), nonDefault)
	if len(nonDefault) != 0 {
		t.Errorf("non-default common keys = %v, want none (the operator sets no whitelist option)", nonDefault)
	}
}

// whitelistFilter simulates the keystone side of a service upload:
// SService.PerformConfig -> saveConfigs(whiteList=CommonWhitelistOptionMap)
// -> filterOptions keeps only the whitelist keys when the target service is
// the common service (pkg/keystone/models/configs.go, services.go).
func whitelistFilter(cfg *jsonutils.JSONDict) *jsonutils.JSONDict {
	ret := jsonutils.NewDict()
	for _, k := range cfg.SortedKeys() {
		if isWhitelistOption(k) {
			v, err := cfg.Get(k)
			if err != nil {
				continue
			}
			ret.Add(v, k)
		}
	}
	return ret
}

// TestBootstrapNonWebconsoleUploadLacksApiServer pins why keystone's
// SystemInit must seed api_server: the operator sets no whitelist key, and
// jsonutils.Marshal drops empty string fields, so a component's merged
// options carry no api_server. A service which uploads its merged config
// (OptionManager Upload) seeds the common config (whitelist filtered) without
// api_server. SyncServiceConfig -- which only adds missing keys -- then adds
// api_server on top of whatever a service already uploaded, so the upload
// cannot block the seed.
func TestBootstrapNonWebconsoleUploadLacksApiServer(t *testing.T) {
	oc, cfg := newBootstrapCluster()

	ropt, err := NewRegion().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get region config: %v", err)
	}
	_, rcommon, rremote := SplitConfig(ropt)

	// region does not set api_server (the operator sets no whitelist key) and
	// the empty value is dropped by jsonutils.Marshal, so region's common
	// bucket has no api_server while it still carries the other common options.
	if rcommon.Contains("api_server") {
		t.Errorf("region common bucket should not contain api_server (empty values are dropped by Marshal)")
	}
	if !rcommon.Contains("time_zone") {
		t.Errorf("region common bucket should still contain time_zone")
	}
	// region has operator-set remote keys (dns_server), so its keystone
	// service config is non-empty and the service uploads on first sync.
	if !rremote.Contains("dns_server") {
		t.Errorf("region remote config should contain dns_server, got %v", rremote.SortedKeys())
	}

	// Simulate the service upload path (mcclientServiceConfigSession.Merge +
	// Upload): s.config = Marshal(options) updated with the service config,
	// then keystone keeps only the whitelist keys for the common service.
	uploaded := jsonutils.Marshal(ropt).(*jsonutils.JSONDict)
	uploaded.Update(rremote)
	commonSeeded := whitelistFilter(uploaded)
	if commonSeeded.Length() == 0 {
		t.Fatalf("service-seeded common config should not be empty")
	}
	if commonSeeded.Contains("api_server") {
		t.Errorf("service-seeded common config should not contain api_server")
	}
	t.Logf("service-seeded common config: %d keys, no api_server; SyncServiceConfig adds it",
		commonSeeded.Length())
}

// fakeConfigSession mimics mcclientServiceConfigSession (mergeconf.go): Merge
// updates the options with the service config and the common config, Upload
// records the uploaded (merged) config. IsRemote returns false so that
// StartOptionManager does not register the services watch.
type fakeConfigSession struct {
	serviceConf *jsonutils.JSONDict // nil = service config empty
	commonConf  *jsonutils.JSONDict // nil = common config empty
	config      *jsonutils.JSONDict // last merged config, set by Merge
	uploads     []*jsonutils.JSONDict
}

func (s *fakeConfigSession) Merge(opts interface{}, serviceType string, serviceVersion string) bool {
	merged := false
	s.config = jsonutils.Marshal(opts).(*jsonutils.JSONDict)
	if s.serviceConf != nil {
		s.config.Update(s.serviceConf)
		merged = true
	}
	if s.commonConf != nil {
		s.config.Update(s.commonConf)
		merged = true
	}
	if merged {
		if err := s.config.Unmarshal(opts); err != nil {
			return false
		}
	}
	return merged
}

func (s *fakeConfigSession) Upload() {
	s.uploads = append(s.uploads, s.config)
}

func (s *fakeConfigSession) IsRemote() bool { return false }

// TestOptionManagerEmptyCommonConfigLeavesApiServerBlank pins the service
// side of the window: a service which starts before the common config is
// seeded (or while keystone is still down) merges nothing and keeps running
// with the empty api_server from the slim ConfigMap. webconsole log.Fatalf's
// on it ("--api-server must specified") and crash-loops until the seed
// arrives; every other service silently runs with the blank value until the
// next sync (watch event or the 30-minute ConfigSyncPeriodSeconds refresh).
func TestOptionManagerEmptyCommonConfigLeavesApiServerBlank(t *testing.T) {
	opt := &wboptions.WebConsoleOptions{}
	opt.ApiServer = "" // as loaded from the slim ConfigMap

	fake := &fakeConfigSession{}
	commonopts.StartOptionManagerWithSessionDriver(opt, 1800, "webconsole", "", nil, fake)

	if opt.ApiServer != "" {
		t.Errorf("api_server should still be blank, got %q", opt.ApiServer)
	}
	if len(fake.uploads) != 0 {
		t.Errorf("service should not upload when nothing merged, got %d uploads", len(fake.uploads))
	}
}

// TestOptionManagerMergesSeededCommonConfig pins the recovery path: once the
// common config is seeded, the next sync merges api_server into the options
// and uploads the merged config. The seed bumps the common service
// config_version, which fires a services watch event; NeedSync matches the
// common service for every service, so running services pick the seed up
// immediately instead of waiting for the 30-minute refresh.
func TestOptionManagerMergesSeededCommonConfig(t *testing.T) {
	opt := &wboptions.WebConsoleOptions{}
	opt.ApiServer = ""

	commonConf := jsonutils.NewDict()
	commonConf.Add(jsonutils.NewString("https://lb.example.com"), "api_server")
	commonConf.Add(jsonutils.NewString("Asia/Shanghai"), "time_zone")

	fake := &fakeConfigSession{commonConf: commonConf}
	commonopts.StartOptionManagerWithSessionDriver(opt, 1800, "webconsole", "", nil, fake)

	if opt.ApiServer != "https://lb.example.com" {
		t.Errorf("api_server should be merged from the common config, got %q", opt.ApiServer)
	}
	if len(fake.uploads) != 1 {
		t.Errorf("service should upload the merged config once, got %d uploads", len(fake.uploads))
	}

	// The seed event: keystone PerformConfig increments the common service
	// config_version, the informer pushes an update event and every service's
	// OptionManager matches it via NeedSync (serviceType == "common").
	dat := jsonutils.NewDict()
	dat.Add(jsonutils.NewString("common"), "type")
	if !commonopts.OptionManager.NeedSync(dat) {
		t.Errorf("NeedSync should match the common service config event")
	}
	// A per-service event of another service must not match webconsole.
	dat2 := jsonutils.NewDict()
	dat2.Add(jsonutils.NewString("compute_v2"), "type")
	if commonopts.OptionManager.NeedSync(dat2) {
		t.Errorf("NeedSync should not match compute_v2 for a webconsole manager")
	}
}

// TestOptionManagerUploadWithoutApiServer pins the service side of the upload:
// a service whose own service config is non-empty (the operator seeded it via
// syncServiceConfig) but whose common config is still empty merges, detects
// the change and uploads -- and the uploaded config carries no api_server.
// Keystone stores the whitelist keys of that upload into the common config,
// so a common config without api_server can exist. SyncServiceConfig (which
// only adds missing keys) then adds api_server on top of it (see
// TestBootstrapNonWebconsoleUploadLacksApiServer).
func TestOptionManagerUploadWithoutApiServer(t *testing.T) {
	opt := &wboptions.WebConsoleOptions{}
	opt.ApiServer = ""

	serviceConf := jsonutils.NewDict()
	serviceConf.Add(jsonutils.NewBool(true), "enable_auto_login")

	fake := &fakeConfigSession{serviceConf: serviceConf}
	commonopts.StartOptionManagerWithSessionDriver(opt, 1800, "webconsole", "", nil, fake)

	if len(fake.uploads) != 1 {
		t.Fatalf("service should upload once when the service config merged, got %d uploads", len(fake.uploads))
	}
	if fake.uploads[0].Contains("api_server") {
		t.Errorf("uploaded config should not contain api_server (common config empty, slim ConfigMap)")
	}
	if opt.ApiServer != "" {
		t.Errorf("api_server should still be blank (webconsole would Fatalf), got %q", opt.ApiServer)
	}
}

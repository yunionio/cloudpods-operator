package component

import (
	"testing"

	"yunion.io/x/jsonutils"
	"yunion.io/x/onecloud/pkg/cloudcommon/options"

	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	mgrconfig "yunion.io/x/onecloud-operator/pkg/manager/config"
)

type testServiceOptions struct {
	options.CommonOptions

	MyOption    string `default:"foo"`
	OtherOption string `default:"bar"`
}

func TestSplitConfig(t *testing.T) {
	opt := &testServiceOptions{}
	opt.MyOption = "baz"           // explicitly set, allowed in remote config
	opt.OtherOption = "bar"        // default value, should be dropped
	opt.Port = 8899                // local only option
	opt.TimeZone = "Asia/Shanghai" // common (whitelist) option, stored in the common config

	local, common, remote := SplitConfig(opt)

	mustContain := []string{"my_option", "port"}
	for _, k := range mustContain {
		if !local.Contains(k) {
			t.Errorf("local config should contain %q", k)
		}
	}
	if local.Contains("other_option") {
		t.Errorf("local config should not contain default value option %q", "other_option")
	}
	if !common.Contains("time_zone") {
		t.Errorf("common config should contain %q", "time_zone")
	}
	if local.Contains("time_zone") {
		t.Errorf("local config should not contain common option %q", "time_zone")
	}
	if !remote.Contains("my_option") {
		t.Errorf("remote config should contain %q", "my_option")
	}
	for _, k := range []string{"other_option", "port", "time_zone"} {
		if remote.Contains(k) {
			t.Errorf("remote config should not contain %q", k)
		}
	}
}

func TestSplitConfigNonStruct(t *testing.T) {
	local, common, remote := SplitConfig("not-a-struct")
	if local.String() != `"not-a-struct"` {
		t.Errorf("unexpected local config: %s", local.String())
	}
	if common.Length() != 0 {
		t.Errorf("common config should be empty, got %s", common.String())
	}
	if remote.Length() != 0 {
		t.Errorf("remote config should be empty, got %s", remote.String())
	}

	local, common, remote = SplitConfig(nil)
	if local.String() != "null" {
		t.Errorf("unexpected local config for nil: %s", local.String())
	}
	if common.Length() != 0 {
		t.Errorf("common config should be empty for nil, got %s", common.String())
	}
	if remote.Length() != 0 {
		t.Errorf("remote config should be empty for nil, got %s", remote.String())
	}

	local, common, remote = SplitConfig(map[string]interface{}{"foo": "bar"})
	if !local.Contains("foo") {
		t.Errorf("local config should contain foo")
	}
	if common.Length() != 0 {
		t.Errorf("common config should be empty for map, got %s", common.String())
	}
	if remote.Length() != 0 {
		t.Errorf("remote config should be empty for map, got %s", remote.String())
	}
}

func TestServiceConfigTargets(t *testing.T) {
	cases := map[v1alpha1.ComponentType]struct {
		name string
		typ  string
	}{
		v1alpha1.GlanceComponentType:     {"glance", "image"},
		v1alpha1.RegionComponentType:     {"region2", "compute_v2"},
		v1alpha1.SchedulerComponentType:  {"scheduler", "scheduler"},
		v1alpha1.APIMapComponentType:     {"apimap", "apimap"},
		v1alpha1.APIGatewayComponentType: {"yunionapi", "yunionapi"},
		v1alpha1.CloudproxyComponentType: {"cloudproxy", "cloudproxy"},
		v1alpha1.KeystoneComponentType:   {"keystone", "identity"},
		v1alpha1.KubeServerComponentType: {"k8s", "k8s"},
		v1alpha1.McpServerComponentType:  {"mcp-server", "mcp-server"},
	}
	for cType, expected := range cases {
		name, typ, ok := GetServiceConfigTarget(cType)
		if !ok {
			t.Errorf("component %q should have service config target", cType)
			continue
		}
		if name != expected.name || typ != expected.typ {
			t.Errorf("component %q target = (%q, %q), want (%q, %q)", cType, name, typ, expected.name, expected.typ)
		}
	}
	// Components whose services call StartOptionManager with an empty
	// service type load only the common service config: they are mapped with
	// an empty serviceType and syncServiceConfig skips the per-service write.
	for _, cType := range []v1alpha1.ComponentType{
		v1alpha1.EsxiAgentComponentType,
		v1alpha1.HostComponentType,
		v1alpha1.HostDeployerComponentType,
	} {
		name, typ, ok := GetServiceConfigTarget(cType)
		if !ok {
			t.Errorf("component %q should have service config target", cType)
			continue
		}
		if name != "" || typ != "" {
			t.Errorf("component %q target = (%q, %q), want empty service type", cType, name, typ)
		}
		if !IsServiceConfigComponent(cType) {
			t.Errorf("component %q should be a service config component", cType)
		}
	}
}

func TestFilterConfigKeepsRequiredOptions(t *testing.T) {
	oc := &v1alpha1.OnecloudCluster{}
	oc.Spec.Region = "region0"
	oc.Spec.Zone = "zone0"
	oc.Spec.LoadBalancerEndpoint = "lb.example.com"
	oc.Spec.ProductVersion = v1alpha1.ProductVersionFullStack
	oc.Spec.Keystone.BootstrapPassword = "secret-password"
	oc.Spec.RegionServer.DNSDomain = "example.com"
	cfg := mgrconfig.NewClusterConfig()

	// keystone bootstrap password can only be set in the local config
	kopt, err := NewKeystone().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get keystone config: %v", err)
	}
	klocal := FilterConfig(kopt)
	if passwd, err := klocal.GetString("bootstrap_admin_user_password"); err != nil || passwd != "secret-password" {
		t.Errorf("keystone bootstrap password = %q, err = %v", passwd, err)
	}
	if reset, err := klocal.Bool("reset_admin_user_password"); err != nil || !reset {
		t.Errorf("keystone reset admin password = %v, err = %v", reset, err)
	}
	for _, k := range []string{"help", "version", "config", "pid_file"} {
		if klocal.Contains(k) {
			t.Errorf("local config should not contain cli only option %q", k)
		}
	}

	// glance enable_remote_executor is local only
	gopt, err := NewGlance().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get glance config: %v", err)
	}
	glocal, _, gremote := SplitConfig(gopt)
	if !glocal.Contains("enable_remote_executor") {
		t.Errorf("glance local config should contain enable_remote_executor")
	}
	if gremote.Contains("enable_remote_executor") {
		t.Errorf("glance remote config should not contain enable_remote_executor")
	}
	if !gremote.Contains("filesystem_store_datadir") {
		t.Errorf("glance remote config should contain filesystem_store_datadir")
	}

	// region dns options are operator managed and can be stored remotely
	ropt, err := NewRegion().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get region config: %v", err)
	}
	_, _, rremote := SplitConfig(ropt)
	if !rremote.Contains("dns_domain") || !rremote.Contains("dns_server") {
		t.Errorf("region remote config should contain dns options, got %v", rremote.SortedKeys())
	}

	// webconsole no longer derives api_server: the operator sets no whitelist
	// option, so api_server is absent from the local, common and remote
	// buckets (it is seeded into the common service config by keystone's
	// SystemInit instead).
	wopt, err := NewWebconsole().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get webconsole config: %v", err)
	}
	wlocal, wcommon, wremote := SplitConfig(wopt)
	if wlocal.Contains("api_server") || wcommon.Contains("api_server") || wremote.Contains("api_server") {
		t.Errorf("webconsole config should not contain api_server (seeded by keystone's SystemInit): local=%v common=%v remote=%v",
			wlocal.Contains("api_server"), wcommon.Contains("api_server"), wremote.Contains("api_server"))
	}
}

func TestFilterConfigNewServiceConfigComponents(t *testing.T) {
	oc := &v1alpha1.OnecloudCluster{}
	oc.Spec.Region = "region0"
	oc.Spec.Zone = "zone0"
	oc.Spec.LoadBalancerEndpoint = "lb.example.com"
	oc.Spec.ProductVersion = v1alpha1.ProductVersionFullStack
	oc.Spec.Keystone.BootstrapPassword = "secret-password"
	oc.Spec.RegionServer.DNSDomain = "example.com"
	cfg := mgrconfig.NewClusterConfig()

	// cloudproxy: operator-set options are kept in the local config and also
	// stored in the remote service config, port is local only and the common
	// options go to the common config
	copt, err := NewCloudproxy().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get cloudproxy config: %v", err)
	}
	clocal, ccommon, cremote := SplitConfig(copt)
	if !cremote.Contains("enable_proxy_agent") || !cremote.Contains("proxy_agent_id") {
		t.Errorf("cloudproxy remote config should contain enable_proxy_agent and proxy_agent_id, got %v", cremote.SortedKeys())
	}
	if !clocal.Contains("enable_proxy_agent") {
		t.Errorf("cloudproxy local config should contain enable_proxy_agent")
	}
	if !clocal.Contains("port") {
		t.Errorf("cloudproxy local config should contain port")
	}
	if !ccommon.Contains("platform_name") {
		t.Errorf("cloudproxy common config should contain platform_name")
	}

	// mcp-server: port is local only, common options go to the common config
	// and default-valued options are dropped from both configs
	mopt, err := NewMcpServer().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get mcp-server config: %v", err)
	}
	mlocal, mcommon, mremote := SplitConfig(mopt)
	if !mlocal.Contains("port") {
		t.Errorf("mcp-server local config should contain port")
	}
	if mremote.Contains("port") {
		t.Errorf("mcp-server remote config should not contain port")
	}
	if !mcommon.Contains("platform_name") {
		t.Errorf("mcp-server common config should contain platform_name")
	}
	for _, k := range []string{"timeout", "server_create_wait_seconds"} {
		if mlocal.Contains(k) || mremote.Contains(k) {
			t.Errorf("mcp-server config should not contain default-valued option %q", k)
		}
	}

	// kubeserver: https_port is not in the blacklist, so the operator-set
	// value is stored remotely; ssl cert/key and auto_sync_table are local
	// only
	kbopt, err := NewKubeserver().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get kubeserver config: %v", err)
	}
	kblocal, _, kbremote := SplitConfig(kbopt)
	if !kbremote.Contains("https_port") {
		t.Errorf("kubeserver remote config should contain https_port, got %v", kbremote.SortedKeys())
	}
	if !kblocal.Contains("ssl_certfile") || !kblocal.Contains("auto_sync_table") {
		t.Errorf("kubeserver local config should contain ssl_certfile and auto_sync_table")
	}

	// esxi-agent: zone, listen_interface and port are local only (blacklist)
	// and the common options go to the common config
	eopt, err := NewEsxiAgent().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get esxi-agent config: %v", err)
	}
	elocal, ecommon, eremote := SplitConfig(eopt)
	if !elocal.Contains("listen_interface") || !elocal.Contains("port") {
		t.Errorf("esxi-agent local config should contain listen_interface and port")
	}
	if eremote.Contains("listen_interface") || eremote.Contains("port") {
		t.Errorf("esxi-agent remote config should not contain listen_interface or port")
	}
	if !ecommon.Contains("platform_name") {
		t.Errorf("esxi-agent common config should contain platform_name")
	}
}

// TestComponentConfigYAML pins the shared local-config writer used by both the
// operator ConfigMap path (newServiceConfigMap) and the docker-compose service
// init (prepare.go syncComponentConfig): a service config component gets the
// filtered local options (its remote options come from the keystone service
// config), while a non-service-config component gets the full config because
// the ConfigMap/config file is its only option source.
func TestComponentConfigYAML(t *testing.T) {
	oc, cfg := newBootstrapCluster()

	// A service config component: the helper filters the config.
	if !IsServiceConfigComponent(v1alpha1.WebconsoleComponentType) {
		t.Fatalf("webconsole should be a service config component")
	}
	wopt, err := NewWebconsole().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get webconsole config: %v", err)
	}
	if wyaml := ComponentConfigYAML(v1alpha1.WebconsoleComponentType, wopt); wyaml != FilterConfig(wopt).YAMLString() {
		t.Errorf("webconsole (service config) config should be the filtered config")
	}

	// A non-service-config component: the helper keeps the full config.
	if IsServiceConfigComponent(v1alpha1.MonitorComponentType) {
		t.Fatalf("monitor should not be a service config component")
	}
	mopt, err := NewMonitor().GetConfig(oc, cfg)
	if err != nil {
		t.Fatalf("get monitor config: %v", err)
	}
	myaml := ComponentConfigYAML(v1alpha1.MonitorComponentType, mopt)
	if myaml != jsonutils.Marshal(mopt).YAMLString() {
		t.Errorf("monitor (not service config) config should be the full config")
	}

	// The full config keeps the whitelist (common) keys which filtering moves
	// to the common bucket: monitor's config file is its only option source.
	mfull, err := jsonutils.ParseYAML(myaml)
	if err != nil {
		t.Fatalf("parse monitor config: %v", err)
	}
	if !mfull.Contains("time_zone") {
		t.Errorf("full monitor config should contain the whitelist key time_zone")
	}
	if FilterConfig(mopt).Contains("time_zone") {
		t.Errorf("filtered monitor config should not contain time_zone")
	}
}

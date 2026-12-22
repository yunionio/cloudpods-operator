package component

import (
	"reflect"

	"yunion.io/x/jsonutils"
	"yunion.io/x/log"
	"yunion.io/x/structarg"

	identityapi "yunion.io/x/onecloud/pkg/apis/identity"

	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
)

// serviceConfigTarget describes the keystone service whose config the
// component loads at startup. A component is only eligible for remote service
// config when its service calls common_options.StartOptionManager.
type serviceConfigTarget struct {
	// serviceName is the keystone service name; it defaults to serviceType
	// when empty. Only glance and region2 are named differently from their
	// service type.
	serviceName string
	serviceType string
}

// serviceConfigTargets maps a component to the keystone service that holds
// its remote service config. The target is the service the component looks
// up via common_options.StartOptionManager: the region service resolves type
// "compute" with version "v2" to "compute_v2" (the region2 service), while
// the scheduler service uses its own type "scheduler".
//
// A component whose service calls StartOptionManager with an empty service
// type (esxi-agent, host, host-deployer) only loads the common service
// config, which keystone's SystemInit seeds on the first initialization. They
// are mapped with an empty serviceType so that their ConfigMaps are filtered
// the same way; syncServiceConfig skips the per-service write for them.
var serviceConfigTargets = map[v1alpha1.ComponentType]serviceConfigTarget{
	v1alpha1.AiProxyComponentType:        {serviceType: "aiproxy"},
	v1alpha1.AnsibleServerComponentType:  {serviceType: "ansible"},
	v1alpha1.APIGatewayComponentType:     {serviceType: "yunionapi"},
	v1alpha1.APIMapComponentType:         {serviceType: "apimap"},
	v1alpha1.BaremetalAgentComponentType: {serviceType: "baremetal"},
	// EE services: billing, bastionhost, extdb, meter, report and suggestion
	// all call common_options.StartOptionManager and load their options from
	// the keystone service config, so they are filtered the same way.
	v1alpha1.BillingComponentType:     {serviceType: "billing"},
	v1alpha1.BastionHostComponentType: {serviceType: "bastionhost"},
	v1alpha1.ExtdbComponentType:       {serviceType: "extdb"},
	v1alpha1.MeterComponentType:       {serviceType: "meter"},
	v1alpha1.ReportComponentType:      {serviceType: "report"},
	v1alpha1.SuggestionComponentType:  {serviceType: "suggestion"},
	v1alpha1.CloudeventComponentType:  {serviceType: "cloudevent"},
	v1alpha1.CloudIdComponentType:     {serviceType: "cloudid"},
	v1alpha1.CloudmonComponentType:    {serviceType: "cloudmon"},
	v1alpha1.GlanceComponentType:      {serviceName: "glance", serviceType: "image"},
	v1alpha1.LLMComponentType:         {serviceType: "llm"},
	v1alpha1.LoggerComponentType:      {serviceType: "log"},
	v1alpha1.NotifyComponentType:      {serviceType: "notify"},
	v1alpha1.RegionComponentType:      {serviceName: "region2", serviceType: "compute_v2"},
	v1alpha1.SchedulerComponentType:   {serviceType: "scheduler"},
	v1alpha1.VpcAgentComponentType:    {serviceType: "vpcagent"},
	v1alpha1.WebconsoleComponentType:  {serviceType: "webconsole"},
	v1alpha1.YunionconfComponentType:  {serviceType: "yunionconf"},
	// cloudproxy calls StartOptionManager with the cloudproxy service type.
	v1alpha1.CloudproxyComponentType: {serviceType: "cloudproxy"},
	// keystone calls StartOptionManager with a DB-based session driver (the
	// identity API is served by itself): the service record is registered as
	// name "keystone" with type "identity" (apis.SERVICE_TYPE_KEYSTONE).
	v1alpha1.KeystoneComponentType: {serviceName: "keystone", serviceType: "identity"},
	// kubeserver calls StartOptionManager with the "k8s" service type.
	v1alpha1.KubeServerComponentType: {serviceType: "k8s"},
	// mcp-server calls StartOptionManager with the "mcp-server" service type
	// (pkg/mcp-server/service), matching the service record registered as
	// name/type "mcp-server".
	v1alpha1.McpServerComponentType: {serviceType: "mcp-server"},
	// Common-config-only components: their services call StartOptionManager
	// with an empty service type, so they load only the common service config
	// (seeded by keystone's SystemInit) and have no per-service remote config.
	v1alpha1.EsxiAgentComponentType:    {serviceType: ""},
	v1alpha1.HostComponentType:         {serviceType: ""},
	v1alpha1.HostDeployerComponentType: {serviceType: ""},
}

// IsServiceConfigComponent returns true when the component service can load
// part of its options from the keystone service config.
func IsServiceConfigComponent(cType v1alpha1.ComponentType) bool {
	_, ok := serviceConfigTargets[cType]
	return ok
}

// GetServiceConfigTarget returns the keystone service that holds the remote
// config of the component.
func GetServiceConfigTarget(cType v1alpha1.ComponentType) (serviceName, serviceType string, ok bool) {
	target, ok := serviceConfigTargets[cType]
	if !ok {
		return "", "", false
	}
	serviceName = target.serviceName
	if serviceName == "" {
		serviceName = target.serviceType
	}
	return serviceName, target.serviceType, true
}

var localOnlyOptionSet = func() map[string]struct{} {
	merged := identityapi.MergeServiceConfigOptions(identityapi.CommonWhitelistOptionMap, identityapi.ServiceBlacklistOptionMap)
	ret := make(map[string]struct{})
	for _, k := range merged["default"] {
		ret[k] = struct{}{}
	}
	return ret
}()

func isLocalOnlyOption(key string) bool {
	_, ok := localOnlyOptionSet[key]
	return ok
}

// whitelistOptionSet holds the common options which are shared by all the
// services and stored in the keystone common service config instead of the
// local config file.
var whitelistOptionSet = func() map[string]struct{} {
	ret := make(map[string]struct{})
	for _, k := range identityapi.CommonWhitelistOptionMap["default"] {
		ret[k] = struct{}{}
	}
	return ret
}()

func isWhitelistOption(key string) bool {
	_, ok := whitelistOptionSet[key]
	return ok
}

// cliOnlyOptions are options which can only be passed from the command line
// and are useless in a config file.
var cliOnlyOptions = map[string]struct{}{
	"help":     {},
	"version":  {},
	"config":   {},
	"pid_file": {},
}

func isCLIOnlyOption(key string) bool {
	_, ok := cliOnlyOptions[key]
	return ok
}

// SplitConfig splits a component options object into:
//   - local: options that must be written to the local config file. This
//     contains options that are not allowed to be stored in the keystone
//     service config, plus options explicitly set by the operator.
//   - common: the common (whitelist) options which are stored in the keystone
//     common service config and loaded by every service. They are kept out of
//     the local config file.
//   - remote: options explicitly set by the operator that can be stored in
//     the keystone service config.
//
// Options that only have their default value are omitted from the local and
// remote configs, since both the operator and the service binary use the same
// option definitions. The common options are kept as they are, so that the
// common service config is seeded with the operator values on the first init.
func SplitConfig(opt interface{}) (local jsonutils.JSONObject, common *jsonutils.JSONDict, remote *jsonutils.JSONDict) {
	full := jsonutils.Marshal(opt)
	common = jsonutils.NewDict()
	remote = jsonutils.NewDict()
	fullDict, ok := full.(*jsonutils.JSONDict)
	if !ok {
		return full, common, remote
	}

	defaults, ok := defaultConfig(opt)
	if !ok {
		// We don't know the default value of each field, so keep the complete
		// config to avoid dropping any option.
		return full, common, remote
	}

	localDict := jsonutils.NewDict()
	for _, k := range fullDict.SortedKeys() {
		val, err := fullDict.Get(k)
		if err != nil {
			continue
		}
		if isWhitelistOption(k) {
			// Common option: stored in the keystone common service config.
			common.Add(val, k)
			continue
		}
		if isLocalOnlyOption(k) {
			if !isCLIOnlyOption(k) {
				localDict.Add(val, k)
			}
			continue
		}
		if defVal, err := defaults.Get(k); err == nil && val.Equals(defVal) {
			// Default value, no need to put it in either config.
			continue
		}
		localDict.Add(val, k)
		remote.Add(val, k)
	}
	return localDict, common, remote
}

// FilterConfig returns the options that must be written to the local config.
func FilterConfig(opt interface{}) jsonutils.JSONObject {
	local, _, _ := SplitConfig(opt)
	return local
}

// ComponentConfigYAML returns the YAML content written to a component's local
// config -- the ConfigMap in the operator and the config file in the
// docker-compose service init. Components whose service loads the keystone
// service config (StartOptionManager, tracked in serviceConfigTargets) only
// need the filtered local options; their remote options come from the keystone
// service config. The remaining components use the ConfigMap/config file as
// their only option source and need the full config.
func ComponentConfigYAML(cType v1alpha1.ComponentType, opt interface{}) string {
	if IsServiceConfigComponent(cType) {
		return FilterConfig(opt).YAMLString()
	}
	return jsonutils.Marshal(opt).YAMLString()
}

// defaultConfig builds a new options object of the same type as opt and applies
// the default values from its struct tags.
func defaultConfig(opt interface{}) (dict *jsonutils.JSONDict, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			log.Warningf("recover from panic while building default config: %v", r)
			dict, ok = nil, false
		}
	}()

	t := reflect.TypeOf(opt)
	if t == nil {
		return nil, false
	}
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, false
	}
	v := reflect.New(t)
	parser, err := structarg.NewArgumentParser(v.Interface(), "", "", "")
	if err != nil {
		return nil, false
	}
	parser.SetDefault()
	d, ok := jsonutils.Marshal(v.Interface()).(*jsonutils.JSONDict)
	if !ok {
		return nil, false
	}
	return d, true
}

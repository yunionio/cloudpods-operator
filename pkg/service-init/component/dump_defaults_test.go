package component

import (
	"encoding/json"
	"fmt"
	"sort"
	"testing"

	apimapoptions "yunion.io/x/onecloud/pkg/apimap/options"
	cloudeventoptions "yunion.io/x/onecloud/pkg/cloudevent/options"
	llmoptions "yunion.io/x/onecloud/pkg/llm/options"
	vpcagentoptions "yunion.io/x/onecloud/pkg/vpcagent/options"

	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
)

func TestDumpDefaults(t *testing.T) {
	dump := map[string]interface{}{}
	for cType := range serviceConfigTargets {
		var opt interface{}
		if cpnt := GetComponent(cType); cpnt != nil {
			opt = cpnt.GetOptions()
		}
		if opt == nil {
			switch cType {
			case v1alpha1.ApiMapComponentType:
				opt = apimapoptions.GetOptions()
			case v1alpha1.CloudeventComponentType:
				opt = &cloudeventoptions.Options
			case v1alpha1.LLMComponentType:
				opt = &llmoptions.Options
			case v1alpha1.VpcAgentComponentType:
				opt = &vpcagentoptions.Options{}
			}
		}
		if opt == nil {
			t.Logf("no options found for %s", cType)
			continue
		}
		def, ok := defaultConfig(opt)
		if !ok {
			t.Logf("cannot build default config for %s", cType)
			continue
		}
		dump[string(cType)] = def.String()
	}
	keys := make([]string, 0, len(localOnlyOptionSet))
	for k := range localOnlyOptionSet {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	dump["_localOnlyKeys"] = keys
	out, err := json.MarshalIndent(dump, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("DEFAULTS_BEGIN")
	fmt.Println(string(out))
	fmt.Println("DEFAULTS_END")
}

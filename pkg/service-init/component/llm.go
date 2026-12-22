package component

import (
	"yunion.io/x/onecloud/pkg/llm/options"
	"yunion.io/x/pkg/errors"

	"yunion.io/x/onecloud-operator/pkg/apis/constants"
	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	"yunion.io/x/onecloud-operator/pkg/controller"
	"yunion.io/x/onecloud-operator/pkg/util/option"
)

func init() {
	RegisterComponent(NewLLM())
}

type llm struct {
	*baseService
}

func NewLLM() Component {
	return &llm{
		baseService: newBaseService(v1alpha1.LLMComponentType, &options.Options),
	}
}

func (r llm) BuildClusterConfigDB(clsCfg *v1alpha1.OnecloudClusterConfig, db v1alpha1.DBConfig) error {
	clsCfg.LLM.DB = db
	return nil
}

func (r llm) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.LLM.CloudUser = user
	return nil
}

func (r llm) GetDefaultDBConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.LLM.DB
}

func (r llm) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.LLM.CloudUser
}

func (r llm) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opt := &options.Options
	if err := option.SetOptionsDefault(opt, constants.ServiceTypeLLM); err != nil {
		return nil, errors.Wrap(err, "set llm option")
	}

	config := cfg.LLM

	switch oc.Spec.GetDbEngine(oc.Spec.LLM.DbEngine) {
	case v1alpha1.DBEngineDameng:
		option.SetDamengOptions(&opt.DBOptions, oc.Spec.Dameng, config.DB)
	case v1alpha1.DBEngineMySQL:
		fallthrough
	default:
		option.SetMysqlOptions(&opt.DBOptions, oc.Spec.Mysql, config.DB)
	}

	option.SetOptionsServiceTLS(&opt.BaseOptions, false)
	option.SetServiceCommonOptions(&opt.CommonOptions, oc, config.ServiceCommonOptions, cfg.CommonConfig)
	opt.Port = config.Port
	opt.AutoSyncTable = true

	return opt, nil
}

func (r llm) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return man.LLM()
}

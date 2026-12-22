package component

import (
	"path"

	"yunion.io/x/onecloud/pkg/cloudcommon/options"
	"yunion.io/x/pkg/errors"

	"yunion.io/x/onecloud-operator/pkg/apis/constants"
	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	"yunion.io/x/onecloud-operator/pkg/controller"
	"yunion.io/x/onecloud-operator/pkg/util/option"
)

func init() {
	RegisterComponent(NewSuggestion())
}

type suggestionOptions struct {
	options.CommonOptions
	options.DBOptions
}

type suggestion struct {
	*baseService
}

func NewSuggestion() Component {
	return &suggestion{
		baseService: newBaseService(v1alpha1.SuggestionComponentType, new(suggestionOptions)),
	}
}

func (r suggestion) BuildClusterConfigDB(clsCfg *v1alpha1.OnecloudClusterConfig, db v1alpha1.DBConfig) error {
	clsCfg.Suggestion.DB = db
	return nil
}

func (r suggestion) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.Suggestion.CloudUser = user
	return nil
}

func (r suggestion) GetDefaultDBConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Suggestion.DB
}

func (r suggestion) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.Suggestion.CloudUser
}

func (r suggestion) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opt := &suggestionOptions{}
	if err := option.SetOptionsDefault(opt, constants.ServiceTypeSuggestion); err != nil {
		return nil, errors.Wrap(err, "set suggestion option")
	}

	config := cfg.Suggestion

	switch oc.Spec.GetDbEngine(oc.Spec.Suggestion.DbEngine) {
	case v1alpha1.DBEngineDameng:
		option.SetDamengOptions(&opt.DBOptions, oc.Spec.Dameng, config.DB)
	case v1alpha1.DBEngineMySQL:
		fallthrough
	default:
		option.SetMysqlOptions(&opt.DBOptions, oc.Spec.Mysql, config.DB)
	}

	option.SetOptionsServiceTLS(&opt.BaseOptions, false)
	option.SetServiceCommonOptions(&opt.CommonOptions, oc, config.ServiceCommonOptions, cfg.CommonConfig)
	opt.AutoSyncTable = true
	opt.SslCertfile = path.Join(constants.CertDir, constants.ServiceCertName)
	opt.SslKeyfile = path.Join(constants.CertDir, constants.ServiceKeyName)
	opt.Port = constants.SuggestionPort

	return opt, nil
}

func (r suggestion) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return controller.NewRegisterEndpointComponent(man,
		v1alpha1.SuggestionComponentType,
		constants.ServiceNameSuggestion,
		constants.ServiceTypeSuggestion,
		man.GetCluster().Spec.Suggestion.Service.NodePort, "")
}

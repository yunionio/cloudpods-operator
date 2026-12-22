package component

import (
	"yunion.io/x/pkg/errors"

	"yunion.io/x/onecloud-operator/pkg/apis/constants"
	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	"yunion.io/x/onecloud-operator/pkg/controller"
	"yunion.io/x/onecloud-operator/pkg/util/option"
)

func init() {
	RegisterComponent(NewBilling())
}

type billing struct {
	*baseService
}

func NewBilling() Component {
	return &billing{
		baseService: newBaseService(v1alpha1.BillingComponentType, new(option.CommonDBOptions)),
	}
}

func (r billing) BuildClusterConfigDB(clsCfg *v1alpha1.OnecloudClusterConfig, db v1alpha1.DBConfig) error {
	clsCfg.Billing.DB = db
	return nil
}

func (r billing) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.Billing.CloudUser = user
	return nil
}

func (r billing) GetDefaultDBConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Billing.DB
}

func (r billing) GetDefaultClickhouseConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Billing.ClickhouseConf
}

func (r billing) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.Billing.CloudUser
}

func (r billing) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opt := &option.CommonDBOptions{}
	if err := option.SetOptionsDefault(opt, constants.ServiceTypeBilling); err != nil {
		return nil, errors.Wrap(err, "set billing option")
	}

	config := cfg.Billing

	switch oc.Spec.GetDbEngine(oc.Spec.Billing.DbEngine) {
	case v1alpha1.DBEngineDameng:
		option.SetDamengOptions(&opt.DBOptions, oc.Spec.Dameng, config.DB)
	case v1alpha1.DBEngineMySQL:
		fallthrough
	default:
		option.SetMysqlOptions(&opt.DBOptions, oc.Spec.Mysql, config.DB)
	}

	option.SetClickhouseOptions(&opt.DBOptions, oc.Spec.Clickhouse, config.ClickhouseConf)
	option.SetOptionsServiceTLS(&opt.BaseOptions, false)
	option.SetServiceCommonOptions(&opt.CommonOptions, oc, config.ServiceCommonOptions, cfg.CommonConfig)

	// TODO: fix this
	// opt.AutoSyncTable = true
	opt.Port = config.Port

	return opt, nil
}

func (r billing) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return controller.NewRegisterEndpointComponent(man,
		v1alpha1.BillingComponentType,
		constants.ServiceNameBilling,
		constants.ServiceTypeBilling,
		man.GetCluster().Spec.Billing.Service.NodePort, "")
}

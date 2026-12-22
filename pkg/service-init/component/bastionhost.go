package component

import (
	"path"

	"yunion.io/x/pkg/errors"

	"yunion.io/x/onecloud-operator/pkg/apis/constants"
	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	"yunion.io/x/onecloud-operator/pkg/controller"
	"yunion.io/x/onecloud-operator/pkg/util/option"
)

func init() {
	RegisterComponent(NewBastionHost())
}

type bastionhost struct {
	*baseService
}

func NewBastionHost() Component {
	return &bastionhost{
		baseService: newBaseService(v1alpha1.BastionHostComponentType, new(option.CommonDBOptions)),
	}
}

func (r bastionhost) BuildClusterConfigDB(clsCfg *v1alpha1.OnecloudClusterConfig, db v1alpha1.DBConfig) error {
	clsCfg.BastionHost.DB = db
	return nil
}

func (r bastionhost) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.BastionHost.CloudUser = user
	return nil
}

func (r bastionhost) GetDefaultDBConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.BastionHost.DB
}

func (r bastionhost) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.BastionHost.CloudUser
}

func (r bastionhost) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opt := &option.CommonDBOptions{}
	if err := option.SetOptionsDefault(opt, constants.ServiceTypeBastionHost); err != nil {
		return nil, errors.Wrap(err, "set bastionhost option")
	}

	config := cfg.BastionHost

	switch oc.Spec.GetDbEngine(oc.Spec.BastionHost.DbEngine) {
	case v1alpha1.DBEngineDameng:
		option.SetDamengOptions(&opt.DBOptions, oc.Spec.Dameng, config.DB)
	case v1alpha1.DBEngineMySQL:
		fallthrough
	default:
		option.SetMysqlOptions(&opt.DBOptions, oc.Spec.Mysql, config.DB)
	}

	option.SetOptionsServiceTLS(&opt.BaseOptions, false)
	option.SetServiceCommonOptions(&opt.CommonOptions, oc, config.ServiceCommonOptions, cfg.CommonConfig)
	// opt.AutoSyncTable = true
	opt.SslCertfile = path.Join(constants.CertDir, constants.ServiceCertName)
	opt.SslKeyfile = path.Join(constants.CertDir, constants.ServiceKeyName)
	opt.Port = config.Port

	return opt, nil
}

func (r bastionhost) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return controller.NewRegisterEndpointComponent(man,
		v1alpha1.BastionHostComponentType,
		constants.ServiceNameBastionHost,
		constants.ServiceTypeBastionHost,
		man.GetCluster().Spec.BastionHost.Service.NodePort, "")
}

package component

import (
	common_options "yunion.io/x/onecloud/pkg/cloudcommon/options"
	"yunion.io/x/pkg/errors"

	"yunion.io/x/onecloud-operator/pkg/apis/constants"
	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	"yunion.io/x/onecloud-operator/pkg/controller"
	"yunion.io/x/onecloud-operator/pkg/util/option"
)

func init() {
	RegisterComponent(NewExtdb())
}

type extdbOptions struct {
	common_options.CommonOptions
	common_options.DBOptions
}

type extdb struct {
	*baseService
}

func NewExtdb() Component {
	return &extdb{
		baseService: newBaseService(v1alpha1.ExtdbComponentType, new(extdbOptions)),
	}
}

func (r extdb) BuildClusterConfigDB(clsCfg *v1alpha1.OnecloudClusterConfig, db v1alpha1.DBConfig) error {
	clsCfg.Extdb.DB = db
	return nil
}

func (r extdb) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.Extdb.CloudUser = user
	return nil
}

func (r extdb) GetDefaultDBConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Extdb.DB
}

func (r extdb) GetDefaultClickhouseConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Extdb.ClickhouseConf
}

func (r extdb) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.Extdb.CloudUser
}

func (r extdb) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opt := &extdbOptions{}
	if err := option.SetOptionsDefault(opt, constants.ServiceTypeExtdb); err != nil {
		return nil, errors.Wrap(err, "set extdb option")
	}

	config := cfg.Extdb

	switch oc.Spec.GetDbEngine(oc.Spec.Extdb.DbEngine) {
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

	opt.AutoSyncTable = true
	opt.Port = config.Port

	return opt, nil
}

func (r extdb) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return controller.NewRegisterEndpointComponent(man,
		v1alpha1.ExtdbComponentType,
		constants.ServiceNameExtdb,
		constants.ServiceTypeExtdb,
		man.GetCluster().Spec.Extdb.Service.NodePort, "")
}

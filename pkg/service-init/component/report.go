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
	RegisterComponent(NewReport())
}

type reportOptions struct {
	common_options.CommonOptions
	common_options.DBOptions
}

type report struct {
	*baseService
}

func NewReport() Component {
	return &report{
		baseService: newBaseService(v1alpha1.ReportComponentType, new(reportOptions)),
	}
}

func (r report) BuildClusterConfigDB(clsCfg *v1alpha1.OnecloudClusterConfig, db v1alpha1.DBConfig) error {
	clsCfg.Report.DB = db
	return nil
}

func (r report) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.Report.CloudUser = user
	return nil
}

func (r report) GetDefaultDBConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Report.DB
}

func (r report) GetDefaultClickhouseConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Report.ClickhouseConf
}

func (r report) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.Report.CloudUser
}

func (r report) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opt := &reportOptions{}
	if err := option.SetOptionsDefault(opt, constants.ServiceTypeReport); err != nil {
		return nil, errors.Wrap(err, "set report option")
	}

	config := cfg.Report

	switch oc.Spec.GetDbEngine(oc.Spec.Report.DbEngine) {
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

func (r report) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return controller.NewRegisterEndpointComponent(man,
		v1alpha1.ReportComponentType,
		constants.ServiceNameReport,
		constants.ServiceTypeReport,
		man.GetCluster().Spec.Report.Service.NodePort, "")
}

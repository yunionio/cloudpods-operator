package component

import (
	"path/filepath"

	common_options "yunion.io/x/onecloud/pkg/cloudcommon/options"
	"yunion.io/x/pkg/errors"

	"yunion.io/x/onecloud-operator/pkg/apis/constants"
	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	"yunion.io/x/onecloud-operator/pkg/controller"
	"yunion.io/x/onecloud-operator/pkg/util/option"
)

func init() {
	RegisterComponent(NewMeter())
}

type meterOptions struct {
	common_options.CommonOptions
	common_options.DBOptions

	BillingFileDirectory    string
	AwsRiPlanIdHandle       string
	CloudratesFileDirectory string
	InfluxdbMeterName       string
	MonthlyBill             bool
}

type meter struct {
	*baseService
}

func NewMeter() Component {
	return &meter{
		baseService: newBaseService(v1alpha1.MeterComponentType, new(meterOptions)),
	}
}

func (r meter) BuildClusterConfigDB(clsCfg *v1alpha1.OnecloudClusterConfig, db v1alpha1.DBConfig) error {
	clsCfg.Meter.DB = db
	return nil
}

func (r meter) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.Meter.CloudUser = user
	return nil
}

func (r meter) GetDefaultDBConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Meter.DB
}

func (r meter) GetDefaultClickhouseConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Meter.ClickhouseConf
}

func (r meter) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.Meter.CloudUser
}

func (r meter) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opt := &meterOptions{}
	if err := option.SetOptionsDefault(opt, constants.ServiceTypeMeter); err != nil {
		return nil, errors.Wrap(err, "set meter option")
	}

	config := cfg.Meter

	switch oc.Spec.GetDbEngine(oc.Spec.Meter.DbEngine) {
	case v1alpha1.DBEngineDameng:
		option.SetDamengOptions(&opt.DBOptions, oc.Spec.Dameng, config.DB)
	case v1alpha1.DBEngineMySQL:
		fallthrough
	default:
		option.SetMysqlOptions(&opt.DBOptions, oc.Spec.Mysql, config.DB)
	}

	option.SetClickhouseOptions(&opt.DBOptions, oc.Spec.Clickhouse, config.ClickhouseConf)
	option.SetOptionsServiceTLS(&opt.BaseOptions, false)
	option.SetServiceCommonOptions(&opt.CommonOptions, oc, config.ServiceDBCommonOptions.ServiceCommonOptions, cfg.CommonConfig)

	opt.BillingFileDirectory = filepath.Join(constants.MeterDataStore, constants.MeterBillingDataDir)
	opt.CloudratesFileDirectory = filepath.Join(constants.MeterDataStore, constants.MeterRatesDataDir)
	opt.AwsRiPlanIdHandle = constants.MeterAwsRiPlanIdHandle
	opt.InfluxdbMeterName = constants.MeterInfluxDB
	opt.MonthlyBill = constants.MeterMonthlyBill

	// TODO: fix this
	opt.AutoSyncTable = true
	opt.Port = config.Port

	return opt, nil
}

func (r meter) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return controller.NewRegisterEndpointComponent(man,
		v1alpha1.MeterComponentType,
		constants.ServiceNameMeter,
		constants.ServiceTypeMeter,
		man.GetCluster().Spec.Meter.Service.NodePort, "")
}

package component

import (
	"path"

	"yunion.io/x/onecloud/pkg/cloudproxy/options"

	"yunion.io/x/onecloud-operator/pkg/apis/constants"
	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	"yunion.io/x/onecloud-operator/pkg/controller"
	"yunion.io/x/onecloud-operator/pkg/util/option"
)

func init() {
	RegisterComponent(NewCloudproxy())
}

type cloudproxy struct {
	*baseService
}

func NewCloudproxy() Component {
	return &cloudproxy{
		baseService: newBaseService(v1alpha1.CloudproxyComponentType, new(options.Options)),
	}
}

func (r cloudproxy) BuildClusterConfigDB(clsCfg *v1alpha1.OnecloudClusterConfig, db v1alpha1.DBConfig) error {
	clsCfg.Cloudproxy.DB = db
	return nil
}

func (r cloudproxy) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.Cloudproxy.CloudUser = user
	return nil
}

func (r cloudproxy) GetDefaultDBConfig(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.DBConfig {
	return &cfg.Cloudproxy.DB
}

func (r cloudproxy) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.Cloudproxy.CloudUser
}

func (r cloudproxy) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opt := &options.Options{}
	if err := option.SetOptionsDefault(opt, constants.ServiceTypeCloudproxy); err != nil {
		return nil, err
	}
	config := cfg.Cloudproxy

	switch oc.Spec.GetDbEngine(oc.Spec.Cloudproxy.DbEngine) {
	case v1alpha1.DBEngineDameng:
		option.SetDamengOptions(&opt.DBOptions, oc.Spec.Dameng, config.DB)
	case v1alpha1.DBEngineMySQL:
		fallthrough
	default:
		option.SetMysqlOptions(&opt.DBOptions, oc.Spec.Mysql, config.DB)
	}

	option.SetOptionsServiceTLS(&opt.CommonOptions.BaseOptions, false)
	option.SetServiceCommonOptions(&opt.CommonOptions, oc, config.ServiceCommonOptions, cfg.CommonConfig)
	opt.AutoSyncTable = true
	opt.SslCertfile = path.Join(constants.CertDir, constants.ServiceCertName)
	opt.SslKeyfile = path.Join(constants.CertDir, constants.ServiceKeyName)

	// opt.EnableAPIServer = true
	opt.EnableProxyAgent = true
	opt.ProxyAgentId = controller.GetDefaultProxyAgentName()

	opt.Port = config.Port
	return opt, nil
}

func (r cloudproxy) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return man.Cloudproxy()
}

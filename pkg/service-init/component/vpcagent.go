package component

import (
	"fmt"
	"path"

	"yunion.io/x/onecloud/pkg/vpcagent/options"
	"yunion.io/x/pkg/errors"

	"yunion.io/x/onecloud-operator/pkg/apis/constants"
	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
	"yunion.io/x/onecloud-operator/pkg/controller"
	"yunion.io/x/onecloud-operator/pkg/util/option"
)

func init() {
	RegisterComponent(NewVpcAgent())
}

type vpcagent struct {
	*baseService
}

func NewVpcAgent() Component {
	return &vpcagent{
		baseService: newBaseService(v1alpha1.VpcAgentComponentType, &options.Options{}),
	}
}

func (r vpcagent) BuildClusterConfigCloudUser(clsCfg *v1alpha1.OnecloudClusterConfig, user v1alpha1.CloudUser) error {
	clsCfg.VpcAgent.CloudUser = user
	return nil
}

func (r vpcagent) GetDefaultCloudUser(cfg *v1alpha1.OnecloudClusterConfig) *v1alpha1.CloudUser {
	return &cfg.VpcAgent.CloudUser
}

func (r vpcagent) GetConfig(oc *v1alpha1.OnecloudCluster, cfg *v1alpha1.OnecloudClusterConfig) (interface{}, error) {
	opts := &options.Options{}
	if err := option.SetOptionsDefault(opts, constants.ServiceTypeVpcagent); err != nil {
		return nil, errors.Wrap(err, "set vpcagent option")
	}

	opts.OvnNorthDatabase = fmt.Sprintf("tcp:%s:%d",
		controller.NewClusterComponentName(
			oc.GetName(),
			v1alpha1.OvnNorthComponentType,
		),
		constants.OvnNorthDbPort,
	)

	config := cfg.VpcAgent
	option.SetOptionsServiceTLS(&opts.BaseOptions, false)
	option.SetServiceCommonOptions(&opts.CommonOptions, oc, config.ServiceCommonOptions, cfg.CommonConfig)
	opts.SslCertfile = path.Join(constants.CertDir, constants.ServiceCertName)
	opts.SslKeyfile = path.Join(constants.CertDir, constants.ServiceKeyName)
	opts.Port = constants.VpcAgentPort

	return opts, nil
}

func (r vpcagent) GetPhaseControl(man controller.ComponentManager) controller.PhaseControl {
	return controller.NewRegisterEndpointComponent(man,
		v1alpha1.VpcAgentComponentType,
		constants.ServiceNameVpcagent,
		constants.ServiceTypeVpcagent,
		man.GetCluster().Spec.VpcAgent.Service.NodePort, "")
}

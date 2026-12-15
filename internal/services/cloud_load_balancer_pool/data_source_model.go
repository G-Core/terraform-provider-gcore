// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_load_balancer_pool

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudLoadBalancerPoolDataSourceModel struct {
	ID                   types.String                                                                     `tfsdk:"id" path:"pool_id,computed"`
	PoolID               types.String                                                                     `tfsdk:"pool_id" path:"pool_id,optional"`
	ProjectID            types.Int64                                                                      `tfsdk:"project_id" path:"project_id,required"`
	RegionID             types.Int64                                                                      `tfsdk:"region_id" path:"region_id,required"`
	AdminStateUp         types.Bool                                                                       `tfsdk:"admin_state_up" json:"admin_state_up,computed"`
	CaSecretID           types.String                                                                     `tfsdk:"ca_secret_id" json:"ca_secret_id,computed"`
	CreatorTaskID        types.String                                                                     `tfsdk:"creator_task_id" json:"creator_task_id,computed"`
	CrlSecretID          types.String                                                                     `tfsdk:"crl_secret_id" json:"crl_secret_id,computed"`
	LbAlgorithm          types.String                                                                     `tfsdk:"lb_algorithm" json:"lb_algorithm,computed"`
	Name                 types.String                                                                     `tfsdk:"name" json:"name,computed"`
	OperatingStatus      types.String                                                                     `tfsdk:"operating_status" json:"operating_status,computed"`
	Protocol             types.String                                                                     `tfsdk:"protocol" json:"protocol,computed"`
	ProvisioningStatus   types.String                                                                     `tfsdk:"provisioning_status" json:"provisioning_status,computed"`
	SecretID             types.String                                                                     `tfsdk:"secret_id" json:"secret_id,computed"`
	TaskID               types.String                                                                     `tfsdk:"task_id" json:"task_id,computed"`
	TimeoutClientData    types.Int64                                                                      `tfsdk:"timeout_client_data" json:"timeout_client_data,computed"`
	TimeoutMemberConnect types.Int64                                                                      `tfsdk:"timeout_member_connect" json:"timeout_member_connect,computed"`
	TimeoutMemberData    types.Int64                                                                      `tfsdk:"timeout_member_data" json:"timeout_member_data,computed"`
	Listeners            customfield.NestedObjectList[CloudLoadBalancerPoolListenersDataSourceModel]      `tfsdk:"listeners" json:"listeners,computed"`
	Loadbalancers        customfield.NestedObjectList[CloudLoadBalancerPoolLoadbalancersDataSourceModel]  `tfsdk:"loadbalancers" json:"loadbalancers,computed"`
	SessionPersistence   customfield.NestedObject[CloudLoadBalancerPoolSessionPersistenceDataSourceModel] `tfsdk:"session_persistence" json:"session_persistence,computed"`
	FindOneBy            *CloudLoadBalancerPoolFindOneByDataSourceModel                                   `tfsdk:"find_one_by"`
}

func (m *CloudLoadBalancerPoolDataSourceModel) toReadParams(_ context.Context) (params cloud.LoadBalancerPoolGetParams, diags diag.Diagnostics) {
	params = cloud.LoadBalancerPoolGetParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.RegionID.IsNull() {
		params.RegionID = param.NewOpt(m.RegionID.ValueInt64())
	}

	return
}

func (m *CloudLoadBalancerPoolDataSourceModel) toListParams(_ context.Context) (params cloud.LoadBalancerPoolListParams, diags diag.Diagnostics) {
	params = cloud.LoadBalancerPoolListParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.RegionID.IsNull() {
		params.RegionID = param.NewOpt(m.RegionID.ValueInt64())
	}
	if !m.FindOneBy.ListenerID.IsNull() {
		params.ListenerID = param.NewOpt(m.FindOneBy.ListenerID.ValueString())
	}
	if !m.FindOneBy.LoadBalancerID.IsNull() {
		params.LoadBalancerID = param.NewOpt(m.FindOneBy.LoadBalancerID.ValueString())
	}
	if !m.FindOneBy.Name.IsNull() {
		params.Name = param.NewOpt(m.FindOneBy.Name.ValueString())
	}

	return
}

type CloudLoadBalancerPoolListenersDataSourceModel struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type CloudLoadBalancerPoolLoadbalancersDataSourceModel struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type CloudLoadBalancerPoolSessionPersistenceDataSourceModel struct {
	CookieName             types.String `tfsdk:"cookie_name" json:"cookie_name,computed"`
	PersistenceGranularity types.String `tfsdk:"persistence_granularity" json:"persistence_granularity,computed"`
	PersistenceTimeout     types.Int64  `tfsdk:"persistence_timeout" json:"persistence_timeout,computed"`
	Type                   types.String `tfsdk:"type" json:"type,computed"`
}

type CloudLoadBalancerPoolFindOneByDataSourceModel struct {
	ListenerID     types.String `tfsdk:"listener_id" query:"listener_id,optional"`
	LoadBalancerID types.String `tfsdk:"load_balancer_id" query:"load_balancer_id,optional"`
	Name           types.String `tfsdk:"name" query:"name,optional"`
}

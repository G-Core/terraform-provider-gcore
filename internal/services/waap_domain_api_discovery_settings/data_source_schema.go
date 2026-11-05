// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_api_discovery_settings

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

var _ datasource.DataSourceWithConfigValidators = (*WaapDomainAPIDiscoverySettingsDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "API Discovery settings control how WAAP scans a domain's API description file and traffic to discover its API paths.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "The domain ID",
				Computed:    true,
			},
			"domain_id": schema.Int64Attribute{
				Description: "The domain ID",
				Required:    true,
			},
			"description_file_location": schema.StringAttribute{
				Description: "The URL of the API description file. This will be periodically scanned if `descriptionFileScanEnabled` is enabled. Supported formats are YAML and JSON, and it must adhere to OpenAPI versions 2, 3, or 3.1.",
				Computed:    true,
			},
			"description_file_scan_enabled": schema.BoolAttribute{
				Description: "Indicates if periodic scan of the description file is enabled",
				Computed:    true,
			},
			"description_file_scan_interval_hours": schema.Int64Attribute{
				Description: "The interval in hours for scanning the description file",
				Computed:    true,
			},
			"traffic_scan_enabled": schema.BoolAttribute{
				Description: "Indicates if traffic scan is enabled. Traffic scan is used to discover undocumented APIs",
				Computed:    true,
			},
			"traffic_scan_interval_hours": schema.Int64Attribute{
				Description: "The interval in hours for scanning the traffic",
				Computed:    true,
			},
		},
	}
}

func (d *WaapDomainAPIDiscoverySettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *WaapDomainAPIDiscoverySettingsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}

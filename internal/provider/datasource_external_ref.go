package provider

import (
	"context"
	"fmt"

	"github.com/Gyro-Hosting/terraform-provider-gyro/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

/* ------------------------------------------------------------------ gyro_external_ref (API 2.48.0) */

type externalRefDS struct{ pd *providerData }

func newExternalRefDataSource() datasource.DataSource { return &externalRefDS{} }

type externalRefDSModel struct {
	ExternalRef types.String `tfsdk:"external_ref"`
	ServiceID   types.Int64  `tfsdk:"service_id"`
	Type        types.String `tfsdk:"type"`
	Status      types.String `tfsdk:"status"`
	ProductLine types.String `tfsdk:"product_line"`
}

func (d *externalRefDS) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_external_ref"
}

func (d *externalRefDS) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Finds the service that has this external_ref (GET /cloud/external-refs/{ref}, exact and case-sensitive). Fails when no service has it.",
		Attributes: map[string]schema.Attribute{
			"external_ref": schema.StringAttribute{Required: true, Description: "The reference to look up, e.g. crm-1042.",
				Validators: []validator.String{stringvalidator.RegexMatches(client.ExternalRefPattern, "must be 1-128 characters of A-Z a-z 0-9 . _ : -"), stringvalidator.NoneOf(".", "..")}},
			"service_id":   schema.Int64Attribute{Computed: true, Description: "Service id (use it as service_id, or gyro_server import id)."},
			"type":         schema.StringAttribute{Computed: true, Description: "Service type, e.g. server."},
			"status":       schema.StringAttribute{Computed: true, Description: "Service status, e.g. active."},
			"product_line": schema.StringAttribute{Computed: true, Description: "Product line, e.g. cloud_server."},
		},
	}
}

func (d *externalRefDS) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	pd, ok := req.ProviderData.(*providerData)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("%T", req.ProviderData))
		return
	}
	d.pd = pd
}

func (d *externalRefDS) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m externalRefDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	x, err := d.pd.c.FindByExternalRef(ctx, m.ExternalRef.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Finding the external_ref failed", err.Error())
		return
	}
	m.ServiceID = types.Int64Value(x.ServiceID)
	m.Type = types.StringValue(x.Type)
	m.Status = types.StringValue(x.Status)
	m.ProductLine = types.StringValue(x.ProductLine)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/Gyro-Hosting/terraform-provider-gyro/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// API 2.48.0: your own unique reference on any service (GET|PUT|DELETE cloud/services/{id}/external_ref).

var (
	_ resource.Resource                = (*serviceExternalRefResource)(nil)
	_ resource.ResourceWithImportState = (*serviceExternalRefResource)(nil)
)

type serviceExternalRefResource struct{ pd *providerData }

func newServiceExternalRefResource() resource.Resource { return &serviceExternalRefResource{} }

type serviceExternalRefModel struct {
	ID          types.String `tfsdk:"id"`
	ServiceID   types.Int64  `tfsdk:"service_id"`
	ExternalRef types.String `tfsdk:"external_ref"`
}

func (r *serviceExternalRefResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_external_ref"
}

func (r *serviceExternalRefResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Your own unique reference (external_ref) on any existing service with a service id: cloud server, container environment, Object / Protected Storage, backup space, load balancer, domain, ... " +
			"Unique per account and case-sensitive. Destroying this resource deletes the reference (the service itself stays). " +
			"Do not use it on a server that sets gyro_server.external_ref: the two would overwrite each other on every apply (a plan that never settles).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Description: "Same as service_id."},
			"service_id": schema.Int64Attribute{Required: true, Description: "Service id (gyro_services, gyro_server.id, client area #number). Changing it replaces the resource.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"external_ref": schema.StringAttribute{Required: true, Description: "1-128 characters of A-Z a-z 0-9 . _ : - , e.g. crm-1042. Changing it is applied in place.",
				Validators: []validator.String{stringvalidator.RegexMatches(client.ExternalRefPattern, "must be 1-128 characters of A-Z a-z 0-9 . _ : -"), stringvalidator.NoneOf(".", "..")}},
		},
	}
}

func (r *serviceExternalRefResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	pd, ok := req.ProviderData.(*providerData)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("%T", req.ProviderData))
		return
	}
	r.pd = pd
}

func (r *serviceExternalRefResource) put(ctx context.Context, m *serviceExternalRefModel) error {
	x, err := r.pd.c.SetServiceExternalRef(ctx, m.ServiceID.ValueInt64(), m.ExternalRef.ValueString())
	if err != nil {
		return err
	}
	m.ID = types.StringValue(strconv.FormatInt(m.ServiceID.ValueInt64(), 10))
	if x.ExternalRef != nil {
		m.ExternalRef = types.StringValue(*x.ExternalRef)
	}
	return nil
}

func (r *serviceExternalRefResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m serviceExternalRefModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &m); err != nil {
		resp.Diagnostics.AddError("Setting the external_ref failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serviceExternalRefResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m serviceExternalRefModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	x, err := r.pd.c.ServiceExternalRef(ctx, m.ServiceID.ValueInt64())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading the external_ref failed", err.Error())
		return
	}
	if x.ExternalRef == nil || *x.ExternalRef == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	m.ID = types.StringValue(strconv.FormatInt(m.ServiceID.ValueInt64(), 10))
	m.ExternalRef = types.StringValue(*x.ExternalRef)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serviceExternalRefResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m serviceExternalRefModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &m); err != nil {
		resp.Diagnostics.AddError("Changing the external_ref failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serviceExternalRefResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m serviceExternalRefModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.pd.c.DeleteServiceExternalRef(ctx, m.ServiceID.ValueInt64()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Deleting the external_ref failed", err.Error())
	}
}

// ImportState accepts the numeric service id (47466) or ref/<external_ref> (ref/crm-1042).
func (r *serviceExternalRefResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	sid, err := importServiceID(ctx, r.pd, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import id", err.Error()+` Use the numeric service id or ref/<external_ref>, e.g. terraform import gyro_service_external_ref.crm ref/crm-1042`)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), strconv.FormatInt(sid, 10))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_id"), sid)...)
}

// importServiceID turns an import id into a service id: digits = the id itself; ref/<external_ref> = GET cloud/external-refs/{ref}.
func importServiceID(ctx context.Context, pd *providerData, id string) (int64, error) {
	sid, _, err := importServiceRef(ctx, pd, id)
	return sid, err
}

// importServiceRef is importServiceID that also returns the lookup answer (nil for a numeric id).
func importServiceRef(ctx context.Context, pd *providerData, id string) (int64, *client.ExternalRefMatch, error) {
	if ref, isRef := strings.CutPrefix(id, "ref/"); isRef {
		if !client.ValidExternalRef(ref) {
			return 0, nil, fmt.Errorf("%q is not a valid external_ref (1-128 characters of A-Z a-z 0-9 . _ : -, not . or ..).", ref)
		}
		if pd == nil {
			return 0, nil, fmt.Errorf("the provider is not configured.")
		}
		x, err := pd.c.FindByExternalRef(ctx, ref)
		if err != nil {
			return 0, nil, fmt.Errorf("finding external_ref %q failed: %s.", ref, err.Error())
		}
		return x.ServiceID, x, nil
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n <= 0 {
		return 0, nil, fmt.Errorf("%q is neither a service id nor ref/<external_ref>.", id)
	}
	return n, nil, nil
}

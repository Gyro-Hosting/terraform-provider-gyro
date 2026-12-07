// Package provider implements the "gyro" Terraform provider on top of the Gyro Public API v1.
package provider

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/Gyro-Hosting/terraform-provider-gyro/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = (*gyroProvider)(nil)

type gyroProvider struct {
	version string
}

// New returns a provider factory.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &gyroProvider{version: version} }
}

type providerModel struct {
	Endpoint     types.String `tfsdk:"endpoint"`
	Token        types.String `tfsdk:"token"`
	Profile      types.String `tfsdk:"profile"`
	AccountID    types.Int64  `tfsdk:"account_id"`
	PollInterval types.Int64  `tfsdk:"poll_interval_seconds"`
	PollTimeout  types.Int64  `tfsdk:"poll_timeout_minutes"`
}

// providerData is handed to resources and data sources.
type providerData struct {
	c            *client.Client
	pollInterval time.Duration
	pollTimeout  time.Duration
}

func (p *gyroProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "gyro"
	resp.Version = p.version
}

func (p *gyroProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage Gyro (gyrohosting.com) cloud servers, SSH keys, mail, object storage, DNS records and more through the Gyro Public API. Servers are chosen by plan (e.g. standart-2-4) and region (e.g. eu-de-1).",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "API base URL. Defaults to $GYRO_ENDPOINT or " + client.DefaultEndpoint + ".",
			},
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Client API key (wck_...). Defaults to $GYRO_TOKEN, then to the gyro CLI profile (see profile). Needs Module:Addons/GyroAPI/cloud_read and, for writes, cloud_write / cloud_order / cloud_delete.",
			},
			"profile": schema.StringAttribute{
				Optional: true,
				Description: "gyro CLI profile to take the API key (and API URL) from when token and $GYRO_TOKEN are not set: ~/.config/gyro/config.toml " +
					"($GYRO_CONFIG_FILE / $XDG_CONFIG_HOME respected); a profile saved with token_storage = \"keyring\" is read from the OS key store " +
					"(macOS Keychain, Windows Credential Manager, Linux Secret Service). Defaults to $GYRO_PROFILE, then the CLI default profile. " +
					"Order: token > $GYRO_TOKEN > profile. Create one with `gyro auth login` or `gyro configure`.",
			},
			"account_id": schema.Int64Attribute{
				Optional: true,
				Description: "Manage another account with your own key (Gyro Public API 2.46.0): the id of an account whose owner added you as a panel user " +
					"(Sub-Accounts; list them with `gyro account list` or GET /accounts). Every request is sent with X-Account-Id and is allowed exactly " +
					"what the panel allows that user (owner-only resources such as API keys, webhooks and reseller customers are refused). " +
					"Omit for your own account. Deliberately NOT read from the environment or the CLI profile: a state belongs to one account, " +
					"changing account_id makes existing resources look deleted (planned for re-creation). Use provider aliases for several accounts.",
			},
			"poll_interval_seconds": schema.Int64Attribute{Optional: true, Description: "Seconds between status polls (default 5)."},
			"poll_timeout_minutes":  schema.Int64Attribute{Optional: true, Description: "Maximum minutes to wait for a server to become ready (default 15)."},
		},
	}
}

func (p *gyroProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := os.Getenv("GYRO_ENDPOINT")
	if !m.Endpoint.IsNull() && !m.Endpoint.IsUnknown() && m.Endpoint.ValueString() != "" {
		endpoint = m.Endpoint.ValueString()
	}
	token := os.Getenv("GYRO_TOKEN")
	if !m.Token.IsNull() && !m.Token.IsUnknown() && m.Token.ValueString() != "" {
		token = m.Token.ValueString()
	}
	if token == "" { // #3462 B7: gyro CLI profile (file or OS key store)
		prof, explicit := os.Getenv("GYRO_PROFILE"), os.Getenv("GYRO_PROFILE") != ""
		if !m.Profile.IsNull() && !m.Profile.IsUnknown() && m.Profile.ValueString() != "" {
			prof, explicit = m.Profile.ValueString(), true
		}
		t, u, _, err := profileToken(prof, explicit)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("profile"), "Reading the gyro CLI profile failed", err.Error())
			return
		}
		token = t
		if u != "" && os.Getenv("GYRO_ENDPOINT") == "" && (m.Endpoint.IsNull() || m.Endpoint.ValueString() == "") {
			endpoint = u
		}
	}
	if token == "" {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Missing Gyro API key",
			"Set the provider \"token\" argument, the GYRO_TOKEN environment variable or a gyro CLI profile (provider \"profile\", GYRO_PROFILE) to a client API key (wck_...).")
		return
	}
	pd := &providerData{
		c:            client.New(endpoint, token, "terraform-provider-gyro/"+p.version),
		pollInterval: 5 * time.Second,
		pollTimeout:  15 * time.Minute,
	}
	if !m.AccountID.IsNull() && !m.AccountID.IsUnknown() {
		if m.AccountID.ValueInt64() < 1 {
			resp.Diagnostics.AddAttributeError(path.Root("account_id"), "Invalid account_id",
				"account_id must be a positive account id from `gyro account list` (omit it for your own account).")
			return
		}
		pd.c.AccountID = strconv.FormatInt(m.AccountID.ValueInt64(), 10)
	}
	if !m.PollInterval.IsNull() && m.PollInterval.ValueInt64() > 0 {
		pd.pollInterval = time.Duration(m.PollInterval.ValueInt64()) * time.Second
	}
	if !m.PollTimeout.IsNull() && m.PollTimeout.ValueInt64() > 0 {
		pd.pollTimeout = time.Duration(m.PollTimeout.ValueInt64()) * time.Minute
	}
	resp.DataSourceData = pd
	resp.ResourceData = pd
}

func (p *gyroProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{newServerResource, newSSHKeyResource, newWebhookResource, newCustomerResource, newAPIKeyResource, newMailboxResource, newAliasResource, newBucketResource, newBucketWebsiteResource, newBucketCorsResource, newStorageKeyResource, newDNSRecordResource, newAppResource, newLoadBalancerResource, newDNSZoneResource, newDNSRRsetResource, newFirewallResource, newSecurityGroupResource, newServerSecurityGroupsResource, newContainerServiceResource, newDNSAcmeKeyResource, newServerRdnsResource, newBucketObjectLockResource, newBucketNoncurrentResource, newServerTemplateResource, newServerIPResource, newContainerNotifyResource, newStorageMountResource, newProjectResource, newServiceProjectResource, newServerDiskResource, newServiceLabelResource, newContainerImageResource, newContainerPipelineResource, newStorageServiceResource, newContainerEnvironmentResource, newContainerLogsResource, newContainerScheduleResource, newBucketNotificationResource, newBucketAlertResource,
		newVPCResource, newSubnetResource, newServerNICResource, newPortForwardResource, // VPC, API 2.29.0 (v0.30.0)
		newContainerVPCResource,                                                   // VPC V2, API 2.34.0 (v0.32.0)
		newServerPublicIPResource,                                                 // v0.33.0
		newServerAddonResource, newServerAgentResource, newRegistryPolicyResource, // #3462 tur 1, v0.37.0
		newSnapScheduleResource,       // #3462 madde 10, v0.38.0
		newBackupSpaceResource,        // API 2.44.0, v0.40.0
		newServiceExternalRefResource} // API 2.48.0, v0.43.0
}

func (p *gyroProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newProductsDataSource, newLocationsDataSource, newImagesDataSource, newServicesDataSource, newAppsDataSource,
		newContainerSizesDataSource, newPrepaidEstimateDataSource, // API 2.17.4
		newAccountLimitsDataSource,                         // API 2.26.0
		newContainerEnvironmentDataSource,                  // API 2.27.0
		newVPCDataSource,                                   // API 2.29.0
		newBackupSpaceDataSource, newBackupPlansDataSource, // API 2.44.0
		newExternalRefDataSource} // API 2.48.0
}

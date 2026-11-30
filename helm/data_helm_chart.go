// Copyright IBM Corp. 2017, 2026
// SPDX-License-Identifier: MPL-2.0

package helm

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"helm.sh/helm/v3/pkg/action"
)

var (
	_ datasource.DataSource              = &HelmChart{}
	_ datasource.DataSourceWithConfigure = &HelmChart{}
)

func NewHelmChart() datasource.DataSource {
	return &HelmChart{}
}

// HelmChart represents a data source for retrieving Helm chart metadata.
type HelmChart struct {
	meta *Meta
}

type HelmChartModel struct {
	Chart              types.String `tfsdk:"chart"`
	Devel              types.Bool   `tfsdk:"devel"`
	ID                 types.String `tfsdk:"id"`
	Keyring            types.String `tfsdk:"keyring"`
	Name               types.String `tfsdk:"name"`
	APIVersion         types.String `tfsdk:"api_version"`
	Home               types.String `tfsdk:"home"`
	Description        types.String `tfsdk:"description"`
	Icon               types.String `tfsdk:"icon"`
	AppVersion         types.String `tfsdk:"app_version"`
	Type               types.String `tfsdk:"type"`
	KubeVersion        types.String `tfsdk:"kube_version"`
	PassCredentials    types.Bool   `tfsdk:"pass_credentials"`
	Repository         types.String `tfsdk:"repository"`
	RepositoryCaFile   types.String `tfsdk:"repository_ca_file"`
	RepositoryCertFile types.String `tfsdk:"repository_cert_file"`
	RepositoryKeyFile  types.String `tfsdk:"repository_key_file"`
	RepositoryPassword types.String `tfsdk:"repository_password"`
	RepositoryUsername types.String `tfsdk:"repository_username"`
	Verify             types.Bool   `tfsdk:"verify"`
	Version            types.String `tfsdk:"version"`
}

func (d *HelmChart) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.meta = req.ProviderData.(*Meta)
	}
}

func (d *HelmChart) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_chart"
}

func (d *HelmChart) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Data source to retrieve metadata for a Helm chart.",
		Attributes: map[string]schema.Attribute{
			"api_version": schema.StringAttribute{
				Computed:    true,
				Description: "The chart API version.",
			},
			"app_version": schema.StringAttribute{
				Computed:    true,
				Description: "The chart's application version.",
			},
			"chart": schema.StringAttribute{
				Required:    true,
				Description: "Chart name to retrieve. A path may be used.",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "A one-sentence description of the chart.",
			},
			"devel": schema.BoolAttribute{
				Optional:    true,
				Description: "Use chart development versions, too. Equivalent to version '>0.0.0-0'. If version is set, this is ignored.",
			},
			"home": schema.StringAttribute{
				Computed:    true,
				Description: "The chart's home page.",
			},
			"icon": schema.StringAttribute{
				Computed:    true,
				Description: "The URL to an icon representing the chart.",
			},
			"id": schema.StringAttribute{
				Computed: true,
			},
			"keyring": schema.StringAttribute{
				Optional:    true,
				Description: "Location of public keys used for verification. Used only if verify is true.",
			},
			"kube_version": schema.StringAttribute{
				Computed:    true,
				Description: "The version of Kubernetes required by the chart.",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the chart.",
			},
			"pass_credentials": schema.BoolAttribute{
				Optional:    true,
				Description: "Pass credentials to all domains.",
			},
			"repository": schema.StringAttribute{
				Optional:    true,
				Description: "Repository where to locate the requested chart. If it is a URL, the chart is retrieved without adding the repository.",
			},
			"repository_ca_file": schema.StringAttribute{
				Optional:    true,
				Description: "The repository's CA file.",
			},
			"repository_cert_file": schema.StringAttribute{
				Optional:    true,
				Description: "The repository's cert file.",
			},
			"repository_key_file": schema.StringAttribute{
				Optional:    true,
				Description: "The repository's cert key file.",
			},
			"repository_password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Password for HTTP basic authentication.",
			},
			"repository_username": schema.StringAttribute{
				Optional:    true,
				Description: "Username for HTTP basic authentication.",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "The chart type.",
			},
			"verify": schema.BoolAttribute{
				Optional:    true,
				Description: "Verify the chart package before loading it.",
			},
			"version": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The chart version to retrieve. If not specified, the latest version is retrieved.",
			},
		},
	}
}

func (d *HelmChart) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state HelmChartModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.Keyring.IsNull() || state.Keyring.IsUnknown() {
		if !state.Verify.IsNull() && state.Verify.ValueBool() {
			state.Keyring = types.StringValue(os.ExpandEnv("$HOME/.gnupg/pubring.gpg"))
		} else {
			state.Keyring = types.StringValue("")
		}
	}

	// Chart metadata retrieval does not need a Kubernetes-backed Helm configuration.
	resp.Diagnostics.Append(OCIRegistryLogin(
		ctx,
		d.meta,
		&action.Configuration{},
		d.meta.RegistryClient,
		state.Repository.ValueString(),
		state.Chart.ValueString(),
		state.RepositoryUsername.ValueString(),
		state.RepositoryPassword.ValueString(),
	)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Reuse the chart path handling used by the template data source.
	templateModel := HelmTemplateModel{
		Chart:              state.Chart,
		Devel:              state.Devel,
		Keyring:            state.Keyring,
		PassCredentials:    state.PassCredentials,
		Repository:         state.Repository,
		RepositoryCaFile:   state.RepositoryCaFile,
		RepositoryCertFile: state.RepositoryCertFile,
		RepositoryKeyFile:  state.RepositoryKeyFile,
		RepositoryPassword: state.RepositoryPassword,
		RepositoryUsername: state.RepositoryUsername,
		Verify:             state.Verify,
		Version:            state.Version,
	}
	cpo, chartName, diags := chartPathOptionsModel(&templateModel, d.meta, &action.ChartPathOptions{})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	chart, _, diags := getChartModel(ctx, &templateModel, d.meta, chartName, cpo)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if chart.Metadata == nil {
		resp.Diagnostics.AddError(
			"Chart metadata is missing",
			fmt.Sprintf("The chart at %q does not contain metadata.", chartName),
		)
		return
	}

	state.ID = types.StringValue(chart.Metadata.Name)
	state.Name = types.StringValue(chart.Metadata.Name)
	state.APIVersion = types.StringValue(chart.Metadata.APIVersion)
	state.Home = types.StringValue(chart.Metadata.Home)
	state.Description = types.StringValue(chart.Metadata.Description)
	state.Icon = types.StringValue(chart.Metadata.Icon)
	state.AppVersion = types.StringValue(chart.Metadata.AppVersion)
	state.Type = types.StringValue(chart.Metadata.Type)
	state.KubeVersion = types.StringValue(chart.Metadata.KubeVersion)
	state.Version = types.StringValue(chart.Metadata.Version)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

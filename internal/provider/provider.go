// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// ymusicProviderModel maps provider schema data to a Go type.
type ymusicProviderModel struct {
	ClientID     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
	RefreshToken types.String `tfsdk:"refresh_token"`
}

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider = &ymusicProvider{}
	// _ provider.ProviderWithFunctions = &ymusicProvider{}.
)

// New is a helper function to simplify provider server and testing implementation.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ymusicProvider{
			version: version,
		}
	}
}

// ymusicProvider is the provider implementation.
type ymusicProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// Metadata returns the provider type name.
func (p *ymusicProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "ymusic"
	resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *ymusicProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with YouTube Music API.",
		Attributes: map[string]schema.Attribute{
			"client_id": schema.StringAttribute{
				Description: "OAuth 2.0 Client ID for YouTube Music API. May also be provided via YMUSIC_CLIENT_ID environment variable.",
				Optional:    true,
			},
			"client_secret": schema.StringAttribute{
				Description: "OAuth 2.0 Client Secret for YouTube Music API. May also be provided via YMUSIC_CLIENT_SECRET environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
			"refresh_token": schema.StringAttribute{
				Description: "OAuth 2.0 Refresh Token for YouTube Music API. May also be provided via YMUSIC_REFRESH_TOKEN environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *ymusicProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring ymusic client")

	// Retrieve provider data from configuration
	var config ymusicProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// If practitioner provided a configuration value for any of the
	// attributes, it must be a known value.

	if config.ClientID.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_id"),
			"Unknown ymusic API Client ID",
			"The provider cannot create the ymusic API client as there is an unknown configuration value for the ymusic API client ID. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the YMUSIC_CLIENT_ID environment variable.",
		)
	}

	if config.ClientSecret.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_secret"),
			"Unknown ymusic API Client Secret",
			"The provider cannot create the ymusic API client as there is an unknown configuration value for the ymusic API client secret. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the YMUSIC_CLIENT_SECRET environment variable.",
		)
	}

	if config.RefreshToken.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("refresh_token"),
			"Unknown ymusic API Refresh Token",
			"The provider cannot create the ymusic API client as there is an unknown configuration value for the ymusic API refresh token. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the YMUSIC_REFRESH_TOKEN environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.

	clientID := os.Getenv("YMUSIC_CLIENT_ID")
	clientSecret := os.Getenv("YMUSIC_CLIENT_SECRET")
	refreshToken := os.Getenv("YMUSIC_REFRESH_TOKEN")

	if !config.ClientID.IsNull() {
		clientID = config.ClientID.ValueString()
	}

	if !config.ClientSecret.IsNull() {
		clientSecret = config.ClientSecret.ValueString()
	}

	if !config.RefreshToken.IsNull() {
		refreshToken = config.RefreshToken.ValueString()
	}

	// If any of the expected configurations are missing, return
	// errors with provider-specific guidance.

	if clientID == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_id"),
			"Missing ymusic API Client ID",
			"The provider cannot create the ymusic API client as there is a missing or empty value for the ymusic API client ID. "+
				"Set the client_id value in the configuration or use the YMUSIC_CLIENT_ID environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if clientSecret == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_secret"),
			"Missing ymusic API Client Secret",
			"The provider cannot create the ymusic API client as there is a missing or empty value for the ymusic API client secret. "+
				"Set the client_secret value in the configuration or use the YMUSIC_CLIENT_SECRET environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if refreshToken == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("refresh_token"),
			"Missing ymusic API Refresh Token",
			"The provider cannot create the ymusic API client as there is a missing or empty value for the ymusic API refresh token. "+
				"Set the refresh_token value in the configuration or use the YMUSIC_REFRESH_TOKEN environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	ctx = tflog.SetField(ctx, "ymusic_client_id", clientID)
	ctx = tflog.SetField(ctx, "ymusic_client_secret", clientSecret)
	ctx = tflog.SetField(ctx, "ymusic_refresh_token", refreshToken)
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "ymusic_client_secret", "ymusic_refresh_token")

	tflog.Debug(ctx, "Creating ymusic client")

	// Use a background context for OAuth so Terraform cancellation does not kill token refresh
	ctxAuth := context.Background()

	// Create OAuth2 configuration
	oauth2Config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		Scopes: []string{
			youtube.YoutubeScope, // Full access
			// Or use youtube.YoutubeReadonlyScope for read-only
		},
	}

	// Create OAuth2 token from refresh token
	token := &oauth2.Token{
		RefreshToken: refreshToken,
	}

	// Create token source
	tokenSource := oauth2Config.TokenSource(ctxAuth, token)

	// Create YouTube service client
	youtubeService, err := youtube.NewService(ctxAuth, option.WithTokenSource(tokenSource))
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create YouTube API Client",
			"An unexpected error occurred when creating the YouTube API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"YouTube Client Error: "+err.Error(),
		)
		return
	}

	// Make the YouTube client available during DataSource and Resource type Configure methods.
	resp.DataSourceData = youtubeService
	resp.ResourceData = youtubeService

	tflog.Info(ctx, "Configured ymusic client", map[string]any{"success": true})
}

// DataSources defines the data sources implemented in the provider.
func (p *ymusicProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewPlaylistDataSource,
		NewPlaylistDetailDataSource,
	}
}

// Resources defines the resources implemented in the provider.
func (p *ymusicProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewPlaylistResource,
	}
}

func (p *ymusicProvider) Functions(_ context.Context) []func() function.Function {
	return []func() function.Function{
		// NewComputeTaxFunction,
	}
}

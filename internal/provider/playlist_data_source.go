// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/api/youtube/v3"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &playlistDataSource{}
	_ datasource.DataSourceWithConfigure = &playlistDataSource{}
)

// playlistDataSourceModel maps the data source schema data.
type playlistDataSourceModel struct {
	ChannelID types.String    `tfsdk:"channel_id"`
	ID        types.String    `tfsdk:"id"`
	Playlists []playlistModel `tfsdk:"playlists"`
}

// playlistModel maps playlist schema data.
type playlistModel struct {
	PlaylistID   types.String `tfsdk:"id"`
	Title        types.String `tfsdk:"title"`
	ItemCount    types.Int64  `tfsdk:"item_count"`
	ChannelID    types.String `tfsdk:"channel_id"`
	ChannelTitle types.String `tfsdk:"channel_title"`
}

// NewPlaylistDataSource is a helper function to simplify the provider implementation.
func NewPlaylistDataSource() datasource.DataSource {
	return &playlistDataSource{}
}

// playlistDataSource is the data source implementation.
type playlistDataSource struct {
	client *youtube.Service
}

// Metadata returns the data source type name.
func (d *playlistDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_playlists"
}

// Schema defines the schema for the data source.
func (d *playlistDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches the list of playlists.",
		Attributes: map[string]schema.Attribute{
			"channel_id": schema.StringAttribute{
				Description: "Optional channel ID. If omitted, playlists for the authenticated user are listed.",
				Optional:    true,
			},
			"id": schema.StringAttribute{
				Description: "Placeholder identifier attribute.",
				Computed:    true,
			},
			"playlists": schema.ListNestedAttribute{
				Description: "List of playlists.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "ID of the playlist.",
							Computed:    true,
						},
						"title": schema.StringAttribute{
							Description: "Title of the playlist.",
							Computed:    true,
						},
						"item_count": schema.Int64Attribute{
							Description: "Number of items in the playlist.",
							Computed:    true,
						},
						"channel_id": schema.StringAttribute{
							Description: "ID of the channel that owns the playlist.",
							Computed:    true,
						},
						"channel_title": schema.StringAttribute{
							Description: "Title of the channel that owns the playlist.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

// Read refreshes the Terraform state with the latest data.
func (d *playlistDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state playlistDataSourceModel

	// Read config (channel_id input)
	diags := req.Config.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Decide whether to use mine=true or channelId
	channelID := ""
	if !state.ChannelID.IsNull() && !state.ChannelID.IsUnknown() {
		channelID = state.ChannelID.ValueString()
	}

	playlists, err := d.getAllPlaylists(ctx, 50, channelID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read YouTube Playlists",
			err.Error(),
		)
		return
	}

	// Map response to state
	state.Playlists = playlists
	state.ID = types.StringValue("ymusic_playlists")

	// Set state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Configure adds the provider configured client to the data source.
func (d *playlistDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Add a nil check when handling ProviderData because Terraform
	// sets that data after it calls the ConfigureProvider RPC.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*youtube.Service)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *youtube.Service, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

// getAllPlaylists fetches all playlists for the authenticated user
func (d *playlistDataSource) getAllPlaylists(ctx context.Context, maxResults int64, channelID string) ([]playlistModel, error) {
	var playlists []playlistModel
	pageToken := ""

	// Use a background context with timeout to avoid Terraform context cancellation during long API calls
	ctxFetch, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for {
		// Fetch playlists
		playlistsCall := d.client.Playlists.List([]string{"snippet", "contentDetails"}).
			MaxResults(maxResults).
			Context(ctxFetch)

		// If a channel ID is provided, use that; otherwise use mine=true
		if channelID != "" {
			playlistsCall = playlistsCall.ChannelId(channelID)
		} else {
			playlistsCall = playlistsCall.Mine(true)
		}

		if pageToken != "" {
			playlistsCall = playlistsCall.PageToken(pageToken)
		}

		playlistsResponse, err := playlistsCall.Do()
		if err != nil {
			return nil, fmt.Errorf("error fetching playlists: %w", err)
		}

		// Map each playlist
		for _, playlist := range playlistsResponse.Items {
			playlistModel := playlistModel{
				PlaylistID:   types.StringValue(playlist.Id),
				Title:        types.StringValue(playlist.Snippet.Title),
				ItemCount:    types.Int64Value(int64(playlist.ContentDetails.ItemCount)),
				ChannelID:    types.StringValue(playlist.Snippet.ChannelId),
				ChannelTitle: types.StringValue(playlist.Snippet.ChannelTitle),
			}
			playlists = append(playlists, playlistModel)
		}

		// Check if there are more pages
		pageToken = playlistsResponse.NextPageToken
		if pageToken == "" {
			break
		}
	}

	return playlists, nil
}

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
	_ datasource.DataSource              = &playlistDetailDataSource{}
	_ datasource.DataSourceWithConfigure = &playlistDetailDataSource{}
)

// playlistDetailDataSourceModel maps the data source schema data.
type playlistDetailDataSourceModel struct {
	PlaylistID   types.String `tfsdk:"playlist_id"`
	ID           types.String `tfsdk:"id"`
	Title        types.String `tfsdk:"title"`
	Description  types.String `tfsdk:"description"`
	ItemCount    types.Int64  `tfsdk:"item_count"`
	ChannelID    types.String `tfsdk:"channel_id"`
	ChannelTitle types.String `tfsdk:"channel_title"`
	Videos       []videoModel `tfsdk:"videos"`
}

// videoModel maps video data
type videoModel struct {
	VideoID  types.String `tfsdk:"video_id"`
	Title    types.String `tfsdk:"title"`
	Position types.Int64  `tfsdk:"position"`
}

// NewPlaylistDetailDataSource is a helper function to simplify the provider implementation.
func NewPlaylistDetailDataSource() datasource.DataSource {
	return &playlistDetailDataSource{}
}

// playlistDetailDataSource is the data source implementation.
type playlistDetailDataSource struct {
	client *youtube.Service
}

// Metadata returns the data source type name.
func (d *playlistDetailDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_playlist"
}

// Schema defines the schema for the data source.
func (d *playlistDetailDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches details of a specific playlist including all videos.",
		Attributes: map[string]schema.Attribute{
			"playlist_id": schema.StringAttribute{
				Description: "ID of the playlist to fetch.",
				Required:    true,
			},
			"id": schema.StringAttribute{
				Description: "ID of the playlist.",
				Computed:    true,
			},
			"title": schema.StringAttribute{
				Description: "Title of the playlist.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of the playlist.",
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
			"videos": schema.ListNestedAttribute{
				Description: "List of videos in the playlist.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"video_id": schema.StringAttribute{
							Description: "ID of the video.",
							Computed:    true,
						},
						"title": schema.StringAttribute{
							Description: "Title of the video.",
							Computed:    true,
						},
						"position": schema.Int64Attribute{
							Description: "Position of the video in the playlist.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

// Read refreshes the Terraform state with the latest data.
func (d *playlistDetailDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config playlistDetailDataSourceModel

	// Read configuration
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Fetch playlist details
	playlist, err := d.getPlaylist(ctx, config.PlaylistID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read YouTube Playlist",
			err.Error(),
		)
		return
	}

	// Set state
	diags = resp.State.Set(ctx, playlist)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Configure adds the provider configured client to the data source.
func (d *playlistDetailDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

// getPlaylist fetches a playlist and its videos from YouTube API
func (d *playlistDetailDataSource) getPlaylist(ctx context.Context, playlistID string) (*playlistDetailDataSourceModel, error) {
	// Use a background context with timeout to avoid cancellations
	ctxFetch, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Fetch playlist details
	playlistCall := d.client.Playlists.List([]string{"snippet", "contentDetails"}).
		Id(playlistID).
		Context(ctxFetch)

	playlistResponse, err := playlistCall.Do()
	if err != nil {
		return nil, fmt.Errorf("error fetching playlist: %w", err)
	}

	if len(playlistResponse.Items) == 0 {
		return nil, fmt.Errorf("playlist not found: %s", playlistID)
	}

	playlist := playlistResponse.Items[0]

	// Fetch playlist items (videos)
	var videos []videoModel
	pageToken := ""

	for {
		playlistItemsCall := d.client.PlaylistItems.List([]string{"snippet", "contentDetails"}).
			PlaylistId(playlistID).
			MaxResults(50).
			Context(ctxFetch)

		if pageToken != "" {
			playlistItemsCall = playlistItemsCall.PageToken(pageToken)
		}

		playlistItemsResponse, err := playlistItemsCall.Do()
		if err != nil {
			return nil, fmt.Errorf("error fetching playlist items: %w", err)
		}

		// Map videos
		for _, item := range playlistItemsResponse.Items {
			videos = append(videos, videoModel{
				VideoID:  types.StringValue(item.Snippet.ResourceId.VideoId),
				Title:    types.StringValue(item.Snippet.Title),
				Position: types.Int64Value(int64(item.Snippet.Position)),
			})
		}

		// Check if there are more pages
		pageToken = playlistItemsResponse.NextPageToken
		if pageToken == "" {
			break
		}
	}

	// Build the playlist model
	playlistModel := &playlistDetailDataSourceModel{
		PlaylistID:   types.StringValue(playlist.Id),
		ID:           types.StringValue(playlist.Id),
		Title:        types.StringValue(playlist.Snippet.Title),
		Description:  types.StringValue(playlist.Snippet.Description),
		ItemCount:    types.Int64Value(int64(playlist.ContentDetails.ItemCount)),
		ChannelID:    types.StringValue(playlist.Snippet.ChannelId),
		ChannelTitle: types.StringValue(playlist.Snippet.ChannelTitle),
		Videos:       videos,
	}

	return playlistModel, nil
}

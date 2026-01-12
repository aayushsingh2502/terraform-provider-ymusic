// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/api/youtube/v3"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &playlistResource{}
	_ resource.ResourceWithConfigure   = &playlistResource{}
	_ resource.ResourceWithImportState = &playlistResource{}
)

// playlistResourceModel maps the resource schema data.
type playlistResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Title         types.String `tfsdk:"title"`
	Description   types.String `tfsdk:"description"`
	PrivacyStatus types.String `tfsdk:"privacy_status"`
	LastUpdated   types.String `tfsdk:"last_updated"`
}

// NewPlaylistResource is a helper function to simplify the provider implementation.
func NewPlaylistResource() resource.Resource {
	return &playlistResource{}
}

// playlistResource is the resource implementation.
type playlistResource struct {
	client *youtube.Service
}

// Metadata returns the resource type name.
func (r *playlistResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_playlist"
}

// Schema defines the schema for the resource.
func (r *playlistResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an youtube playlist.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Playlist ID.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"title": schema.StringAttribute{
				Description: "Title of the playlist.",
				Required:    true,
			},

			"description": schema.StringAttribute{
				Description: "Description of the playlist.",
				Optional:    true,
			},
			"privacy_status": schema.StringAttribute{
				Description: "Privacy status of the playlist. Possible values are 'public', 'private', and 'unlisted'.",
				Optional:    true,
			},
			"last_updated": schema.StringAttribute{
				Description: "The timestamp of the last update to the playlist.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *playlistResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	r.client = client
}

// Create a new resource.
func (r *playlistResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from plan
	var plan playlistResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// defaults
	description := plan.Description.ValueString()
	privacy := plan.PrivacyStatus.ValueString()
	if plan.Description.IsNull() {
		description = ""
	}
	if plan.PrivacyStatus.IsNull() {
		privacy = "private"
	}

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pl := &youtube.Playlist{
		Snippet: &youtube.PlaylistSnippet{
			Title:       plan.Title.ValueString(),
			Description: description,
		},
		Status: &youtube.PlaylistStatus{
			PrivacyStatus: privacy,
		},
	}

	insertCall := r.client.Playlists.Insert([]string{"snippet", "status"}, pl)
	createdPl, err := insertCall.Context(ctxTimeout).Do()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating YouTube playlist",
			"Could not create YouTube playlist, unexpected error: "+err.Error(),
		)
		return
	}

	// Map response to resource schema
	plan.ID = types.StringValue(createdPl.Id)
	plan.Description = types.StringValue(createdPl.Snippet.Description)
	plan.PrivacyStatus = types.StringValue(createdPl.Status.PrivacyStatus)
	plan.LastUpdated = types.StringValue(time.Now().UTC().Format(time.RFC3339))

	// Set state to fully populated data
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)

}

// Read resource information.
func (r *playlistResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Get current state
	var state playlistResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Fetch playlist details
	playlistCall := r.client.Playlists.List([]string{"snippet", "contentDetails", "status"}).
		Id(state.ID.ValueString()).
		Context(ctxTimeout)

	playlistResponse, err := playlistCall.Do()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading YouTube Playlist",
			"Could not read YouTube playlist ID "+state.ID.ValueString()+": "+err.Error(),
		)
		return
	}

	if len(playlistResponse.Items) == 0 {
		resp.Diagnostics.AddError(
			"Playlist Not Found",
			"YouTube playlist with ID "+state.ID.ValueString()+" was not found.",
		)
		return
	}

	playlist := playlistResponse.Items[0]

	// Update state with refreshed data
	state.Title = types.StringValue(playlist.Snippet.Title)
	state.Description = types.StringValue(playlist.Snippet.Description)
	state.PrivacyStatus = types.StringValue(playlist.Status.PrivacyStatus)

	// Preserve last_updated to avoid drift; only refresh real API fields
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *playlistResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Retrieve values from plan
	var plan playlistResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Prepare updated playlist
	pl := &youtube.Playlist{
		Id: plan.ID.ValueString(),
		Snippet: &youtube.PlaylistSnippet{
			Title:       plan.Title.ValueString(),
			Description: plan.Description.ValueString(),
		},
		Status: &youtube.PlaylistStatus{
			PrivacyStatus: plan.PrivacyStatus.ValueString(),
		},
	}

	updateCall := r.client.Playlists.Update([]string{"snippet", "status"}, pl)
	_, err := updateCall.Context(ctxTimeout).Do()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating YouTube Playlist",
			"Could not update YouTube playlist ID "+plan.ID.ValueString()+": "+err.Error(),
		)
		return
	}

	// Update last_updated timestamp
	plan.LastUpdated = types.StringValue(time.Now().UTC().Format(time.RFC3339))

	// Set state to fully populated data
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *playlistResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Retrieve values from state
	var state playlistResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Delete existing playlist
	err := r.client.Playlists.Delete(state.ID.ValueString()).Context(ctxTimeout).Do()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Deleting YouTube Playlist",
			"Could not delete playlist ID "+state.ID.ValueString()+", unexpected error: "+err.Error(),
		)
		return
	}
}

func (r *playlistResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Retrieve import ID and save to id attribute
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccPlaylistDataSource_list(t *testing.T) {
	testAccPreCheck(t)

	channelID := os.Getenv("YMUSIC_TEST_CHANNEL_ID")
	if channelID == "" {
		t.Skip("set YMUSIC_TEST_CHANNEL_ID to run playlist list data source test")
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "ymusic" {}

data "ymusic_playlists" "test" {
  channel_id = %q
}
`, channelID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.ymusic_playlists.test", "id", "ymusic_playlists"),
					resource.TestCheckResourceAttrSet("data.ymusic_playlists.test", "playlists.#"),
				),
			},
		},
	})
}

func TestAccPlaylistDataSource_detail(t *testing.T) {
	testAccPreCheck(t)

	playlistID := os.Getenv("YMUSIC_TEST_PLAYLIST_ID")
	if playlistID == "" {
		t.Skip("set YMUSIC_TEST_PLAYLIST_ID to run playlist detail data source test")
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "ymusic" {}

data "ymusic_playlist" "test" {
  playlist_id = %q
}
`, playlistID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.ymusic_playlist.test", "id", playlistID),
					resource.TestCheckResourceAttr("data.ymusic_playlist.test", "playlist_id", playlistID),
					resource.TestCheckResourceAttrSet("data.ymusic_playlist.test", "title"),
					resource.TestCheckResourceAttrSet("data.ymusic_playlist.test", "videos.#"),
				),
			},
		},
	})
}

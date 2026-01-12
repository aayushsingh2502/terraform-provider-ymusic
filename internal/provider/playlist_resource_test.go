// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccPlaylistResource_basic(t *testing.T) {
	testAccPreCheck(t)

	title1 := fmt.Sprintf("tf-acc-%s", acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum))
	title2 := fmt.Sprintf("tf-acc-%s", acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccPlaylistResourceConfig(title1, "managed by terraform"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("ymusic_playlist.test", "id"),
					resource.TestCheckResourceAttr("ymusic_playlist.test", "title", title1),
					resource.TestCheckResourceAttr("ymusic_playlist.test", "privacy_status", "unlisted"),
				),
			},
			{
				Config: testAccPlaylistResourceConfig(title2, "updated by terraform"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ymusic_playlist.test", "title", title2),
					resource.TestCheckResourceAttr("ymusic_playlist.test", "description", "updated by terraform"),
				),
			},
			{
				ResourceName:      "ymusic_playlist.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"last_updated",
				},
			},
		},
	})
}

func testAccPlaylistResourceConfig(title, desc string) string {
	return fmt.Sprintf(`
provider "ymusic" {}

resource "ymusic_playlist" "test" {
  title          = %q
  description    = %q
  privacy_status = "unlisted"
}
`, title, desc)
}

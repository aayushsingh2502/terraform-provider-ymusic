terraform {
  required_providers {
    ymusic = {
      source = "aayushsingh/learnings/ymusic"
    }
  }
}

provider "ymusic" {
  # Uses environment variables:
  # - YMUSIC_CLIENT_ID
  # - YMUSIC_CLIENT_SECRET  
  # - YMUSIC_REFRESH_TOKEN
}

resource "ymusic_playlist" "my_playlists" {
  title          = "My Learning Terraform Playlist"
  description    = "A playlist created using Terraform"
  privacy_status = "private"
}

resource "ymusic_playlist" "think_school" {
  title          = "Think School"
  description    = "Think school videos"
  privacy_status = "private"
}
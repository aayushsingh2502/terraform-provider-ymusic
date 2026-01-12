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

# Get all playlists (set channel_id if you want a specific channel; otherwise uses the authenticated user)
data "ymusic_playlists" "my_playlists" {
  channel_id = "UCDRKHPQdGzS5XC-Ev_3mCcA"
}

# Get details of a specific playlist with all videos
data "ymusic_playlist" "favorites" {
  playlist_id = "PLFLuKeyELOLfysH-BkEF-BVX_TLUn1KpU" # replace with any playlist ID you want
}

# Output all playlists
output "all_playlists" {
  value = data.ymusic_playlists.my_playlists.playlists
}

# Output specific playlist details (uncomment when you add a playlist_id)
output "favorites_playlist" {
  value = {
    title       = data.ymusic_playlist.favorites.title
    description = data.ymusic_playlist.favorites.description
    video_count = data.ymusic_playlist.favorites.item_count
    videos      = data.ymusic_playlist.favorites.videos
  }
}

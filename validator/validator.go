package validator

import (
	"fmt"

	"hls-validator/fetcher"
	"hls-validator/models"
)

func Validate(input string) error {
	content, err := fetcher.Fetch(input)
	if err != nil {
		return fmt.Errorf("fetching content: %w", err)
	}

	playlist, err := Parse(content)
	if err != nil {
		return fmt.Errorf("parsing playlist: %w", err)
	}

	return validatePlaylist(playlist)
}

func validatePlaylist(playlist *models.Playlist) error {
	if playlist.TargetDuration == 0 {
		return fmt.Errorf("missing target duration")
	}

	if len(playlist.Segments) == 0 {
		return fmt.Errorf("no segments found")
	}

	fmt.Printf("✅ Target duration: %d seconds\n", playlist.TargetDuration)
	fmt.Printf("✅ Found %d segments\n", len(playlist.Segments))

	return nil
}

package validator

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"hls-validator/models"
)

const (
	RequiredHeader    = "#EXTM3U"
	TargetDurationTag = "#EXT-X-TARGETDURATION:"
	SegmentTag        = "#EXTINF:"
)

func Parse(content string) (*models.Playlist, error) {
	lines := strings.Split(content, "\n")

	if err := validateHeader(lines); err != nil {
		return nil, err
	}

	info := &models.Playlist{
		Segments: make([]models.Segment, 0),
	}

	for lineNum, line := range lines {
		line := strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if err := parseLine(line, lineNum, info); err != nil {
			return nil, err
		}
	}

	return info, nil
}

func validateHeader(lines []string) error {
	if len(lines) == 0 {
		return fmt.Errorf("playlist is empty")
	}

	firstLine := strings.TrimSpace(lines[0])
	if firstLine != RequiredHeader {
		return fmt.Errorf("missing %s header, got: %s", RequiredHeader, firstLine)
	}

	fmt.Printf("✅ Has %s header\n", RequiredHeader)
	return nil
}

func parseLine(line string, lineNum int, info *models.Playlist) error {
	switch {
	case strings.HasPrefix(line, TargetDurationTag):
		return parseTargetDuration(line, lineNum, info)
	case !strings.HasPrefix(line, "#"):
		segment := models.Segment{URI: line}
		info.Segments = append(info.Segments, segment)
	}
	return nil
}

func parseTargetDuration(line string, lineNum int, info *models.Playlist) error {
	durStr := strings.TrimPrefix(line, TargetDurationTag)
	dur, err := strconv.Atoi(durStr)

	if err != nil {
		return fmt.Errorf("line %d: invalid target duration '%s': %w",
			lineNum+1, durStr, err)
	}

	info.TargetDuration = dur
	fmt.Printf("✅ Target duration: %d seconds\n", dur)
	return nil
}

func parseArgs() (string, error) {
	if len(os.Args) < 2 {
		fmt.Println("Usage: hls-validator <file-or-url>")
		os.Exit(1)
	}

	return os.Args[1], nil
}

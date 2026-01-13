package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func Fetch(input string) (string, error) {
	if isURL(input) {
		return fetchURL(input)
	}
	return readFile(input)
}

func isURL(input string) bool {
	return strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://")
}

func fetchURL(path string) (string, error) {
	resp, err := http.Get(path)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("got status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response %w", err)
	}

	return string(body), nil
}

func readFile(name string) (string, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("couldn't read file: %w", err)
	}
	return string(data), nil
}

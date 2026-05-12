package network

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Tag struct {
	Name string `json:"name"`
}

// FetchLatestTag queries the GitHub API for the most recent tag on a repository.
// Returns the tag name (e.g., "v0.1.0") or an error.
func FetchLatestTag(owner string, repo string) (string, error) {
	requestURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/tags", owner, repo)

	res, err := http.Get(requestURL)

	if err != nil {
		return "", err
	}

	defer res.Body.Close()

	var data []Tag
	err = json.NewDecoder(res.Body).Decode(&data)

	if err != nil {
		return "", err
	}

	if len(data) > 0 {
		return data[0].Name, nil
	}

	return "", fmt.Errorf("no tags found for %s/%s", owner, repo)
}

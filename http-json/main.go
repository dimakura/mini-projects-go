package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type GithubProfile struct {
	Id        int    `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarUrl string `json:"avatar_url"`
	Followers int    `json:"followers"`
	Following int    `json:"fFollowing"`
}

func parseUsername() (string, error) {
	args := os.Args
	if len(args) < 2 {
		return "", errors.New("usage: ghprofile octocat")
	}

	return strings.TrimSpace(args[1]), nil
}

func fetchProfile(username string) (*GithubProfile, error) {
	resp, err := http.Get("https://api.github.com/users/" + username)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user %q not found", username)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API error: %s", resp.Status)
	}

	dec := json.NewDecoder(resp.Body)
	profile := &GithubProfile{}
	if err := dec.Decode(&profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func prettyPrintProfile(profile *GithubProfile) {
	fmt.Printf("%s (%s)\n-----\n", profile.Name, profile.Login)
	fmt.Printf("ID:        %d\n", profile.Id)
	fmt.Printf("Picture:   %s\n", profile.AvatarUrl)
	fmt.Printf("Followers: %d\n", profile.Followers)
	fmt.Printf("Following: %d\n", profile.Following)
}

func main() {
	assertNoError := func(err error) {
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
	}

	username, err := parseUsername()
	assertNoError(err)

	profile, err := fetchProfile(username)
	assertNoError(err)

	prettyPrintProfile(profile)
}

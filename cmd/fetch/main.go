package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	const baseURL = "https://adventofcode.com"

	session, err := sessionToken()
	if err != nil {
		log.Fatal(err)
	}

	year, day := 2020, 2
	url := fmt.Sprintf("%s/%d/day/%d/input", baseURL, year, day)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal(err)
	}

	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: session,
	})

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		err := resp.Body.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		log.Fatal("Error", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	dir := filepath.Join(strconv.Itoa(year), fmt.Sprintf("day%02d", day))

	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}

	path := filepath.Join(dir, "input.txt")

	fmt.Println("filepath", path)

	if err := os.WriteFile(path, body, 0o644); err != nil {
		log.Fatal(err)
	}

	fmt.Println("wrote file")
}

func sessionToken() (string, error) {
	b, err := os.ReadFile(".aoc-session")
	if err != nil {
		return "", fmt.Errorf("reading session token failed: %w", err)
	}

	return strings.TrimSpace(string(b)), nil
}

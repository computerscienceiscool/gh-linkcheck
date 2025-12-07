package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	defaultTimeout = 10 * time.Second
	defaultOutput  = "output/check_links.md"
	rateLimitDelay = 500 * time.Millisecond
)

type Link struct {
	URL  string
	Text string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: gh-linkcheck <github-raw-url> [output-file]")
		fmt.Println("Example: gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md")
		fmt.Println("         gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md output/custom.md")
		os.Exit(1)
	}

	readmeURL := os.Args[1]
	outputFile := defaultOutput
	if len(os.Args) > 2 {
		outputFile = os.Args[2]
	}

	// Fetch README content
	fmt.Printf("Fetching README from: %s\n", readmeURL)
	content, err := fetchContent(readmeURL)
	if err != nil {
		fmt.Printf("Error fetching README: %v\n", err)
		os.Exit(1)
	}

	// Extract all links
	links := extractLinks(content)
	fmt.Printf("Found %d links to check\n", len(links))

	// Check each link
	brokenLinks := []string{}
	for i, link := range links {
		fmt.Printf("[%d/%d] Checking: %s\n", i+1, len(links), link.URL)
		
		status, err := checkLink(link.URL)
		if err != nil || isBroken(status) {
			statusCode := status
			if err != nil {
				statusCode = 0
			}
			
			entry := fmt.Sprintf("%s (%d) - \"%s\"", link.URL, statusCode, link.Text)
			brokenLinks = append(brokenLinks, entry)
			fmt.Printf("  ❌ BROKEN: %s (status: %d)\n", link.URL, statusCode)
		} else {
			fmt.Printf("  ✓ OK: %s\n", link.URL)
		}

		// Rate limiting
		if i < len(links)-1 {
			time.Sleep(rateLimitDelay)
		}
	}

	// Write results to file
	if len(brokenLinks) > 0 {
		err := writeResults(outputFile, brokenLinks)
		if err != nil {
			fmt.Printf("Error writing results: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\n✓ Found %d broken links. Results appended to: %s\n", len(brokenLinks), outputFile)
	} else {
		fmt.Println("\n✓ No broken links found!")
	}
}

// fetchContent retrieves the content from a URL
func fetchContent(url string) (string, error) {
	client := &http.Client{
		Timeout: defaultTimeout,
	}

	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch content: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// extractLinks finds all markdown and plain URLs in the content
func extractLinks(content string) []Link {
	var links []Link
	seen := make(map[string]bool)

	// Extract markdown links [text](url)
	mdLinkRegex := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	matches := mdLinkRegex.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) == 3 {
			text := match[1]
			url := strings.TrimSpace(match[2])
			
			// Skip anchors and mailto links
			if strings.HasPrefix(url, "#") || strings.HasPrefix(url, "mailto:") {
				continue
			}
			
			// Only check http/https links
			if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
				// Don't deduplicate - check each occurrence
				links = append(links, Link{URL: url, Text: text})
			}
		}
	}

	// Extract plain URLs (not already in markdown syntax)
	plainURLRegex := regexp.MustCompile(`(?:^|[^(])(https?://[^\s<>\[\]()]+)`)
	plainMatches := plainURLRegex.FindAllStringSubmatch(content, -1)
	for _, match := range plainMatches {
		if len(match) >= 2 {
			url := strings.TrimSpace(match[1])
			
			// Check if this URL is already captured as a markdown link
			if !seen[url] {
				links = append(links, Link{URL: url, Text: url})
				seen[url] = true
			}
		}
	}

	// Extract HTML links <a href="url">
	htmlLinkRegex := regexp.MustCompile(`<a\s+[^>]*href=["']([^"']+)["'][^>]*>([^<]*)</a>`)
	htmlMatches := htmlLinkRegex.FindAllStringSubmatch(content, -1)
	for _, match := range htmlMatches {
		if len(match) == 3 {
			url := strings.TrimSpace(match[1])
			text := strings.TrimSpace(match[2])
			if text == "" {
				text = url
			}
			
			// Skip anchors and mailto links
			if strings.HasPrefix(url, "#") || strings.HasPrefix(url, "mailto:") {
				continue
			}
			
			// Only check http/https links
			if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
				links = append(links, Link{URL: url, Text: text})
			}
		}
	}

	return links
}

// checkLink verifies if a URL is accessible
func checkLink(url string) (int, error) {
	client := &http.Client{
		Timeout: defaultTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Follow up to 10 redirects
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	resp, err := client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	return resp.StatusCode, nil
}

// isBroken determines if a status code indicates a broken link
func isBroken(statusCode int) bool {
	// Consider these status codes as broken
	brokenCodes := map[int]bool{
		403: true, // Forbidden
		404: true, // Not Found
		410: true, // Gone
		500: true, // Internal Server Error
		502: true, // Bad Gateway
		503: true, // Service Unavailable
		504: true, // Gateway Timeout
	}

	return brokenCodes[statusCode]
}

// writeResults appends broken links to the output file
func writeResults(filename string, brokenLinks []string) error {
	// Create output directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Open file in append mode
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open output file: %w", err)
	}
	defer f.Close()

	// Write each broken link with 2 blank lines between entries
	for i, link := range brokenLinks {
		_, err := f.WriteString(link + "\n")
		if err != nil {
			return fmt.Errorf("failed to write to output file: %w", err)
		}
		
		// Add 2 blank lines between entries (but not after the last one)
		if i < len(brokenLinks)-1 {
			_, err = f.WriteString("\n\n")
			if err != nil {
				return fmt.Errorf("failed to write to output file: %w", err)
			}
		}
	}
	
	// Add final newline
	_, err = f.WriteString("\n")
	if err != nil {
		return fmt.Errorf("failed to write to output file: %w", err)
	}

	return nil
}

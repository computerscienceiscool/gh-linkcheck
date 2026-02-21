package main

import (
	"flag"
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
	defaultTimeout = 30 * time.Second
	defaultOutput  = "output/check_links.md"
	rateLimitDelay = 2 * time.Second
)

type Link struct {
	URL  string
	Text string
}

type LinkResult struct {
	URL         string
	Text        string
	StatusCode  int
	IsRedirect  bool
	RedirectURL string
	IsBroken    bool
	Error       error
}

var (
	skipImages = flag.Bool("skip-images", false, "Skip checking image files (.png, .jpg, .jpeg, .gif, .svg, .webp)")
	skip403    = flag.Bool("skip-403", false, "Don't show 403 Forbidden errors on screen (never written to report)")
)

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) < 1 {
		fmt.Println("Usage: gh-linkcheck [flags] <github-raw-url> [output-file]")
		fmt.Println("\nFlags:")
		fmt.Println("  -skip-images    Skip checking image files (.png, .jpg, .jpeg, .gif, .svg, .webp)")
		fmt.Println("  -skip-403       Don't show 403 Forbidden errors on screen (never written to report)")
		fmt.Println("\nNote: 403 Forbidden errors are always excluded from the output file but shown on screen.")
		fmt.Println("\nExamples:")
		fmt.Println("  gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md")
		fmt.Println("  gh-linkcheck -skip-images https://raw.githubusercontent.com/user/repo/main/README.md")
		fmt.Println("  gh-linkcheck -skip-403 https://raw.githubusercontent.com/user/repo/main/README.md")
		fmt.Println("  gh-linkcheck -skip-images -skip-403 https://raw.githubusercontent.com/user/repo/main/README.md")
		os.Exit(1)
	}

	readmeURL := args[0]
	var outputFile string
	if len(args) > 1 {
		outputFile = args[1]
	} else {
		outputFile = generateOutputFilename(readmeURL)
	}

	// Store the original URL for the output file
	originalURL := readmeURL

	// Convert GitHub blob URL to raw URL if needed
	readmeURL = convertGitHubURL(readmeURL)
	if readmeURL != originalURL {
		fmt.Printf("Converted GitHub URL to raw URL: %s\n", readmeURL)
	}

	// Fetch README content
	fmt.Printf("Fetching README from: %s\n", readmeURL)
	content, err := fetchContent(readmeURL)
	if err != nil {
		fmt.Printf("Error fetching README: %v\n", err)
		os.Exit(1)
	}

	// Extract all links
	allLinks := extractLinks(content)

	// Filter out image links if flag is set
	links := []Link{}
	skippedImages := 0
	for _, link := range allLinks {
		if *skipImages && isImageURL(link.URL) {
			skippedImages++
			continue
		}
		links = append(links, link)
	}

	fmt.Printf("Found %d links to check", len(links))
	if *skipImages && skippedImages > 0 {
		fmt.Printf(" (%d image links skipped)", skippedImages)
	}
	fmt.Println()

	// Check each link
	brokenLinks := []string{}
	redirectLinks := []string{}

	for i, link := range links {
		fmt.Printf("[%d/%d] Checking: %s\n", i+1, len(links), link.URL)

		result := checkLink(link.URL, link.Text)

		// Always skip 403s from the output file (but show on screen)
		if result.StatusCode == 403 {
			if *skip403 {
				fmt.Printf("  ⚠️  FORBIDDEN (403): %s (not reported per -skip-403 flag)\n", result.URL)
			} else {
				fmt.Printf("  ⚠️  FORBIDDEN (403): %s (shown on screen but not in report)\n", result.URL)
			}
		} else if result.IsBroken {
			entry := fmt.Sprintf("%s (%d) - \"%s\"", result.URL, result.StatusCode, result.Text)
			brokenLinks = append(brokenLinks, entry)
			fmt.Printf("  ❌ BROKEN: %s (status: %d)\n", result.URL, result.StatusCode)
		} else if result.IsRedirect {
			entry := fmt.Sprintf("%s (%d) - \"%s\" → %s", result.URL, result.StatusCode, result.Text, result.RedirectURL)
			redirectLinks = append(redirectLinks, entry)
			fmt.Printf("  ⚠️  REDIRECT: %s → %s\n", result.URL, result.RedirectURL)
		} else {
			fmt.Printf("  ✓ OK: %s\n", result.URL)
		}

		// Rate limiting
		if i < len(links)-1 {
			time.Sleep(rateLimitDelay)
		}
	}

	// Write results to file
	hasIssues := len(brokenLinks) > 0 || len(redirectLinks) > 0

	// Always write results, even if no issues (to show which URL was checked)
	err = writeResults(outputFile, brokenLinks, redirectLinks, originalURL)
	if err != nil {
		fmt.Printf("Error writing results: %v\n", err)
		os.Exit(1)
	}

	if len(brokenLinks) > 0 {
		fmt.Printf("\n❌ Found %d broken links.\n", len(brokenLinks))
	}
	if len(redirectLinks) > 0 {
		fmt.Printf("⚠️  Found %d redirected links (working but should be updated).\n", len(redirectLinks))
	}
	if !hasIssues {
		fmt.Println("\n✓ No broken links or redirects found!")
	}
	fmt.Printf("Results written to: %s\n", outputFile)
}

// isImageURL checks if a URL points to an image file
func isImageURL(url string) bool {
	imageExtensions := []string{".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".bmp", ".ico"}
	urlLower := strings.ToLower(url)
	for _, ext := range imageExtensions {
		if strings.HasSuffix(urlLower, ext) {
			return true
		}
	}
	return false
}

// generateOutputFilename creates an output filename from the URL (e.g. "output/golang-go.md")
func generateOutputFilename(url string) string {
	// Try to extract owner/repo from GitHub URLs
	// Patterns: github.com/owner/repo/... or raw.githubusercontent.com/owner/repo/...
	for _, host := range []string{"raw.githubusercontent.com/", "github.com/"} {
		idx := strings.Index(url, host)
		if idx >= 0 {
			path := url[idx+len(host):]
			parts := strings.SplitN(path, "/", 3)
			if len(parts) >= 2 {
				return filepath.Join("output", parts[0]+"-"+parts[1]+".md")
			}
		}
	}
	// Fallback: use hostname
	cleaned := strings.TrimPrefix(url, "https://")
	cleaned = strings.TrimPrefix(cleaned, "http://")
	host := strings.SplitN(cleaned, "/", 2)[0]
	host = strings.ReplaceAll(host, ":", "-")
	return filepath.Join("output", host+".md")
}

// convertGitHubURL converts GitHub blob URLs to raw URLs
func convertGitHubURL(url string) string {
	// Check if it's a GitHub blob URL
	// Pattern: https://github.com/user/repo/blob/branch/path
	if strings.Contains(url, "github.com") && strings.Contains(url, "/blob/") {
		// Replace github.com with raw.githubusercontent.com
		// Remove /blob/
		converted := strings.Replace(url, "github.com", "raw.githubusercontent.com", 1)
		converted = strings.Replace(converted, "/blob/", "/", 1)
		return converted
	}
	return url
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

	// Extract HTML img src and picture source attributes (without quotes)
	imgSrcRegex := regexp.MustCompile(`(?:src|srcset)=["']([^"']+)["']`)
	imgMatches := imgSrcRegex.FindAllStringSubmatch(content, -1)
	for _, match := range imgMatches {
		if len(match) == 2 {
			url := strings.TrimSpace(match[1])

			// Skip anchors and mailto links
			if strings.HasPrefix(url, "#") || strings.HasPrefix(url, "mailto:") {
				continue
			}

			// Only check http/https links
			if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
				links = append(links, Link{URL: url, Text: "image:" + url})
				seen[url] = true
			}
		}
	}

	// Extract HTML links <a href="url"> (without quotes)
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

	// Extract plain URLs (not already in markdown or HTML syntax)
	plainURLRegex := regexp.MustCompile(`(?:^|[^("'])(https?://[^\s<>"'\[\]()]+)`)
	plainMatches := plainURLRegex.FindAllStringSubmatch(content, -1)
	for _, match := range plainMatches {
		if len(match) >= 2 {
			url := strings.TrimSpace(match[1])

			// Skip URLs already captured by other patterns
			if !seen[url] {
				links = append(links, Link{URL: url, Text: url})
				seen[url] = true
			}
		}
	}

	return links
}

// checkLink verifies if a URL is accessible and detects redirects
func checkLink(url string, text string) LinkResult {
	result := LinkResult{
		URL:  url,
		Text: text,
	}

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
		result.Error = err
		result.IsBroken = true
		result.StatusCode = 0
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode

	// Check if we were redirected (ignore trivial redirects like http->https)
	finalURL := resp.Request.URL.String()
	if finalURL != url && !isTrivialRedirect(url, finalURL) {
		result.IsRedirect = true
		result.RedirectURL = finalURL
	}

	// Check if the link is broken
	result.IsBroken = isBroken(result.StatusCode)

	return result
}

// isTrivialRedirect checks if a redirect is just a minor URL normalization
func isTrivialRedirect(originalURL, finalURL string) bool {
	// http -> https upgrade
	if strings.Replace(originalURL, "http://", "https://", 1) == finalURL {
		return true
	}
	// Trailing slash added or removed
	if strings.TrimRight(originalURL, "/") == strings.TrimRight(finalURL, "/") {
		return true
	}
	// Both combined: http->https + trailing slash
	upgraded := strings.Replace(originalURL, "http://", "https://", 1)
	if strings.TrimRight(upgraded, "/") == strings.TrimRight(finalURL, "/") {
		return true
	}
	return false
}

// isBroken determines if a status code indicates a broken link
func isBroken(statusCode int) bool {
	// Consider these status codes as broken
	brokenCodes := map[int]bool{
		404: true, // Not Found
		410: true, // Gone
		500: true, // Internal Server Error
		502: true, // Bad Gateway
		503: true, // Service Unavailable
		504: true, // Gateway Timeout
	}

	return brokenCodes[statusCode]
}

// writeResults writes broken links and redirects to the output file
func writeResults(filename string, brokenLinks []string, redirectLinks []string, sourceURL string) error {
	// Create output directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Overwrite file with fresh results
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open output file: %w", err)
	}
	defer f.Close()

	// Write URL header with "CHECKED THIS SITE:" label
	_, err = f.WriteString(fmt.Sprintf("CHECKED THIS SITE: %s\n\n", sourceURL))
	if err != nil {
		return fmt.Errorf("failed to write to output file: %w", err)
	}

	// Write broken links section
	if len(brokenLinks) > 0 {
		_, err = f.WriteString("### Broken Links\n\n")
		if err != nil {
			return fmt.Errorf("failed to write to output file: %w", err)
		}

		for _, link := range brokenLinks {
			_, err := f.WriteString(link + "\n")
			if err != nil {
				return fmt.Errorf("failed to write to output file: %w", err)
			}
		}
		_, err = f.WriteString("\n")
		if err != nil {
			return fmt.Errorf("failed to write to output file: %w", err)
		}
	} else {
		_, err = f.WriteString("### Broken Links\n\nNone found ✓\n\n")
		if err != nil {
			return fmt.Errorf("failed to write to output file: %w", err)
		}
	}

	// Write redirect links section
	if len(redirectLinks) > 0 {
		_, err = f.WriteString("### Redirect Links (Update Recommended)\n\n")
		if err != nil {
			return fmt.Errorf("failed to write to output file: %w", err)
		}

		for _, link := range redirectLinks {
			_, err := f.WriteString(link + "\n")
			if err != nil {
				return fmt.Errorf("failed to write to output file: %w", err)
			}
		}
		_, err = f.WriteString("\n")
		if err != nil {
			return fmt.Errorf("failed to write to output file: %w", err)
		}
	} else {
		_, err = f.WriteString("### Redirect Links (Update Recommended)\n\nNone found ✓\n\n")
		if err != nil {
			return fmt.Errorf("failed to write to output file: %w", err)
		}
	}

	// Add separator
	_, err = f.WriteString("---\n\n")
	if err != nil {
		return fmt.Errorf("failed to write to output file: %w", err)
	}

	return nil
}

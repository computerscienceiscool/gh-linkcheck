# gh-linkcheck

A command-line tool to check for broken links in GitHub README files (or any markdown file accessible via URL).

## Features

- Checks all HTTP/HTTPS links in markdown files
- Detects markdown syntax `[text](url)`, plain URLs, and HTML links `<a href="url">`
- Detects HTML image sources (`src`, `srcset`)
- Follows redirects and reports final status (ignores trivial http->https redirects)
- Reports 403 Forbidden on screen but excludes from output file
- Appends broken links to output file with link text for easy reference
- Rate limiting (2s between requests) to avoid overwhelming servers
- 30-second timeout per link
- Auto-converts GitHub blob URLs to raw URLs

## Installation

```bash
# Clone the repository
git clone https://github.com/computerscienceiscool/gh-linkcheck.git
cd gh-linkcheck

# Build the binary
go build -o gh-linkcheck

# (Optional) Install to your PATH
go install
```

Requires Go 1.22 or later. No external dependencies.

## Usage

### Basic usage (default output to `output/check_links.md`):

```bash
gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md
```

### Custom output file:

```bash
gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md output/custom.md
```

### Skip image links:

```bash
gh-linkcheck -skip-images https://raw.githubusercontent.com/user/repo/main/README.md
```

### Hide 403 errors from screen output:

```bash
gh-linkcheck -skip-403 https://raw.githubusercontent.com/user/repo/main/README.md
```

### Check multiple READMEs (results accumulate):

```bash
gh-linkcheck https://raw.githubusercontent.com/facebook/react/main/README.md
gh-linkcheck https://raw.githubusercontent.com/vuejs/vue/main/README.md
gh-linkcheck https://raw.githubusercontent.com/angular/angular/main/README.md
```

### Flags

| Flag | Description |
|------|-------------|
| `-skip-images` | Skip checking image files (.png, .jpg, .jpeg, .gif, .svg, .webp) |
| `-skip-403` | Don't show 403 Forbidden errors on screen (never written to report) |

## Output Format

Broken links are appended to the output file in the following format:

```markdown
CHECKED THIS SITE: https://github.com/user/repo

### Broken Links

https://example.com/broken-page (404) - "Click here for docs"
https://another-broken.com/page (500) - "API Reference"

### Redirect Links (Update Recommended)

https://old-url.com (301) - "Old Link" → https://new-url.com

---
```

Each entry includes:
- The full URL
- HTTP status code (or 0 if the request failed)
- The visible link text from the markdown file
- For redirects: the final destination URL

## What Counts as "Broken"?

The tool flags links with the following HTTP status codes:
- **404** - Not Found
- **410** - Gone
- **500** - Internal Server Error
- **502** - Bad Gateway
- **503** - Service Unavailable
- **504** - Gateway Timeout

403 (Forbidden) is shown on screen but excluded from the report since many sites return 403 for automated requests.

Successful redirects (301/302) that eventually return 200 are reported as redirects (should be updated) but not as broken.

Trivial redirects (http->https, trailing slash) are silently ignored.

## Troubleshooting

**"Error fetching README"**
- Make sure the URL is the raw GitHub URL (`raw.githubusercontent.com`)
- Or use the regular GitHub blob URL — it will be auto-converted
- Make sure the repository is public

**"permission denied"**
- Run: `chmod +x gh-linkcheck`

## Notes

- The tool only checks **public** repositories (no authentication required)
- Results are **appended** to the output file (not overwritten) — delete the output file for a fresh start
- The output directory is created automatically if it doesn't exist
- Zero external dependencies — uses only Go standard library

## License

MIT

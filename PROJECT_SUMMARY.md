# gh-linkcheck Project Summary

## What We Built

A command-line tool in Go that checks for broken links in GitHub README files (or any markdown file accessible via URL).

## Project Structure

```
gh-linkcheck/
├── main.go          # Main application code
├── go.mod           # Go module file
├── README.md        # Full documentation
├── QUICKSTART.md    # Quick start guide
├── test.sh          # Example test script
├── .gitignore       # Git ignore file
└── gh-linkcheck     # Compiled binary (after build)
```

## Features Implemented

✅ **Link Detection**
- Markdown syntax: `[text](url)`
- Plain URLs: `https://example.com`
- HTML links: `<a href="url">text</a>`

✅ **Link Checking**
- HTTP/HTTPS only (skips anchors, mailto)
- Follows redirects (up to 10)
- 10-second timeout per link
- Checks each occurrence separately (no deduplication)

✅ **Broken Link Detection**
Status codes flagged as broken:
- 403 (Forbidden)
- 404 (Not Found)
- 410 (Gone)
- 500 (Internal Server Error)
- 502 (Bad Gateway)
- 503 (Service Unavailable)
- 504 (Gateway Timeout)

✅ **Output Format**
```
https://example.com/broken (404) - "Link Text"

https://another.com/error (500) - "Another Link"
```
- Two blank lines between entries
- Appends to file (no overwrite)
- Auto-creates output directory

✅ **User Experience**
- Progress indicators showing current link being checked
- Summary of total links found
- Clear success/failure messages
- Default output to `output/check_links.md`
- Custom output file support
- Rate limiting (500ms between requests)

## Usage

### Basic
```bash
./gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md
```

### With Custom Output
```bash
./gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md custom.md
```

## How to Build

```bash
# Navigate to project directory
cd gh-linkcheck

# Build the binary
go build -o gh-linkcheck

# Run it
./gh-linkcheck <url>
```

## How to Install Globally

```bash
go install
```

Then use from anywhere:
```bash
gh-linkcheck <url>
```

## Technical Details

- **Language**: Go 1.22
- **Dependencies**: None (uses only standard library)
- **HTTP Client**: 10-second timeout, follows redirects
- **Rate Limiting**: 500ms delay between link checks
- **Regex Patterns**: 
  - Markdown: `\[([^\]]+)\]\(([^)]+)\)`
  - Plain URLs: `(?:^|[^(])(https?://[^\s<>\[\]()]+)`
  - HTML: `<a\s+[^>]*href=["']([^"']+)["'][^>]*>([^<]*)</a>`

## Example Output

When broken links are found, `output/check_links.md` will contain:

```markdown
https://oldsite.com/docs (404) - "Documentation"

https://api.broken.com/v1 (500) - "API Endpoint"

https://forbidden.com/page (403) - "Private Resource"
```

## Next Steps / Potential Enhancements

Ideas for future improvements:
- Add retry logic with exponential backoff
- Support for batch processing multiple files
- JSON output format option
- Configurable timeout via CLI flag
- Parallel link checking for faster execution
- Support for checking relative links within the repository
- Summary statistics at the end
- Color-coded terminal output
- Verbose/quiet modes
- Configuration file support

## Notes

- Only works with **public** GitHub repositories (no authentication)
- Designed to be respectful to servers with rate limiting
- Results accumulate in output file across multiple runs
- Manual deletion of output file needed for fresh start

# Quick Start Guide

## Installation

1. Make sure you have Go installed (version 1.18 or later)
2. Navigate to the project directory
3. Build the tool:
   ```bash
   go build -o gh-linkcheck
   ```

## Usage Examples

### Example 1: Check a README with default output

```bash
./gh-linkcheck https://raw.githubusercontent.com/golang/go/master/README.md
```

This will:
- Fetch the README from the URL
- Check all links in the file
- Write broken links to `output/check_links.md`

### Example 2: Check a README with custom output file

```bash
./gh-linkcheck https://raw.githubusercontent.com/rust-lang/rust/master/README.md my-results.md
```

This writes broken links to `my-results.md` instead.

### Example 3: Run multiple checks (results accumulate)

```bash
./gh-linkcheck https://raw.githubusercontent.com/user1/repo1/main/README.md
./gh-linkcheck https://raw.githubusercontent.com/user2/repo2/main/README.md
./gh-linkcheck https://raw.githubusercontent.com/user3/repo3/main/README.md
```

All broken links will be appended to `output/check_links.md`.

## Understanding the Output

The output file will look like this:

```markdown
https://example.com/broken-page (404) - "Documentation Link"

https://api.example.com/endpoint (500) - "API Reference"

https://oldsite.com/moved (410) - "Old Tutorial"
```

Each line shows:
1. The broken URL
2. The HTTP status code in parentheses
3. The link text that appeared in the README (in quotes)

## Tips

- **Clear previous results**: If you want a fresh start, delete `output/check_links.md` before running
- **Rate limiting**: The tool waits 500ms between checks to be respectful to servers
- **Timeouts**: Each link has a 10-second timeout
- **Redirects**: The tool follows redirects automatically

## Troubleshooting

### "Error fetching README"
- Make sure the URL is the **raw** GitHub URL
- Example: `https://raw.githubusercontent.com/user/repo/main/README.md`
- NOT: `https://github.com/user/repo/blob/main/README.md`

### "No such file or directory"
- Make sure you've built the binary first: `go build -o gh-linkcheck`
- Or run with: `go run main.go <url>`

### Links taking too long
- Some servers are slow to respond
- The default timeout is 10 seconds per link
- You can modify the `defaultTimeout` constant in `main.go` if needed

## Advanced Usage

### Checking non-README files

You can check any markdown file accessible via URL:

```bash
./gh-linkcheck https://raw.githubusercontent.com/user/repo/main/docs/CONTRIBUTING.md
```

### Installing globally

```bash
go install
# Now you can use it from anywhere:
gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md
```

Make sure your `$GOPATH/bin` is in your `$PATH`.

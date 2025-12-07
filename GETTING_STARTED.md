# Getting Started with gh-linkcheck

## 📦 What You Have

You now have a complete, working Go project called `gh-linkcheck` - a tool that checks for broken links in GitHub README files!

## 📁 Project Files

- **main.go** - The main application code
- **go.mod** - Go module definition
- **README.md** - Full documentation
- **QUICKSTART.md** - Quick reference guide
- **PROJECT_SUMMARY.md** - Technical overview
- **test.sh** - Example test script
- **.gitignore** - Git ignore rules
- **gh-linkcheck** - Pre-built binary (ready to use!)

## 🚀 Quick Start (3 Steps)

### Step 1: Extract the files
Download and extract all the files to a folder on your computer.

### Step 2: Make sure Go is installed (if you want to rebuild)
```bash
go version
```
If Go isn't installed, download it from https://go.dev/dl/

### Step 3: Run the tool!

**Option A: Use the pre-built binary** (fastest)
```bash
chmod +x gh-linkcheck  # Make it executable (Mac/Linux)
./gh-linkcheck https://raw.githubusercontent.com/golang/go/master/README.md
```

**Option B: Build from source**
```bash
go build -o gh-linkcheck
./gh-linkcheck https://raw.githubusercontent.com/golang/go/master/README.md
```

**Option C: Run directly with Go**
```bash
go run main.go https://raw.githubusercontent.com/golang/go/master/README.md
```

## 💡 Example Usage

### Check a specific README
```bash
./gh-linkcheck https://raw.githubusercontent.com/microsoft/vscode/main/README.md
```

### Use a custom output file
```bash
./gh-linkcheck https://raw.githubusercontent.com/rust-lang/rust/master/README.md my-results.md
```

### Check multiple READMEs (results accumulate)
```bash
./gh-linkcheck https://raw.githubusercontent.com/facebook/react/main/README.md
./gh-linkcheck https://raw.githubusercontent.com/vuejs/vue/main/README.md
./gh-linkcheck https://raw.githubusercontent.com/angular/angular/main/README.md
```

All broken links go into `output/check_links.md` by default.

## 📊 What the Output Looks Like

After running, check `output/check_links.md`:

```markdown
https://example.com/broken-page (404) - "Documentation Link"

https://old-site.com/moved (410) - "Tutorial"

https://error-site.com/api (500) - "API Reference"
```

Each entry shows:
- The broken URL
- HTTP status code
- The link text from the README

## 🔧 Customization

You can modify these constants in `main.go`:

```go
defaultTimeout = 10 * time.Second    // How long to wait for each link
defaultOutput  = "output/check_links.md"  // Where to save results
rateLimitDelay = 500 * time.Millisecond   // Delay between checks
```

Then rebuild:
```bash
go build -o gh-linkcheck
```

## 🌐 Platform-Specific Notes

### Windows
```bash
go build -o gh-linkcheck.exe
gh-linkcheck.exe https://raw.githubusercontent.com/user/repo/main/README.md
```

### Mac/Linux
```bash
go build -o gh-linkcheck
chmod +x gh-linkcheck
./gh-linkcheck https://raw.githubusercontent.com/user/repo/main/README.md
```

## 📝 Important Notes

1. **Use RAW GitHub URLs**: 
   - ✅ Correct: `https://raw.githubusercontent.com/user/repo/main/README.md`
   - ❌ Wrong: `https://github.com/user/repo/blob/main/README.md`

2. **Results Accumulate**: The tool appends to the output file. To start fresh, delete `output/check_links.md`

3. **Public Repos Only**: This version doesn't support authentication, so it only works with public repositories

4. **Be Patient**: Checking many links takes time due to rate limiting (500ms between checks)

## 🎯 Real-World Example

Let's check the Python language README:

```bash
./gh-linkcheck https://raw.githubusercontent.com/python/cpython/main/README.rst
```

Wait for it to finish, then:

```bash
cat output/check_links.md
```

If there are no broken links, you'll see: `✓ No broken links found!`

## 🔍 Troubleshooting

**"command not found"**
- Make sure you're in the right directory
- On Mac/Linux, use `./gh-linkcheck` not just `gh-linkcheck`
- On Windows, use `gh-linkcheck.exe`

**"Error fetching README"**
- Double-check the URL is the RAW GitHub URL
- Make sure the repository is public
- Check your internet connection

**"permission denied"**
- Run: `chmod +x gh-linkcheck`

## 🎓 Next Steps

1. Read **README.md** for complete documentation
2. Check **QUICKSTART.md** for quick reference
3. Read **PROJECT_SUMMARY.md** for technical details
4. Run **test.sh** for an example test

## 🤝 Contributing

This is your project now! Feel free to:
- Modify the code to fit your needs
- Add new features
- Share it with others
- Create a GitHub repository for it

Happy link checking! 🔗✨

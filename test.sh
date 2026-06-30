#!/bin/bash
# Example test script for gh-linkcheck
# This demonstrates how to use the tool with a real repository

echo "=== gh-linkcheck Test Script ==="
echo ""
echo "This will check the Go programming language README for broken links"
echo ""

# Make sure we're in the right directory
cd "$(dirname "$0")"

# Build if needed
if [ ! -f "./gh-linkcheck" ]; then
    echo "Building gh-linkcheck..."
    go build -o gh-linkcheck
    echo ""
fi

# Run the tool
echo "Running gh-linkcheck on Go's README..."
echo ""
./gh-linkcheck https://raw.githubusercontent.com/golang/go/master/README.md

echo ""
echo "=== Test Complete ==="
echo ""
echo "Check output/check_links.md for any broken links found"

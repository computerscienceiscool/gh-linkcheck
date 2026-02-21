# TODO

## TODO

(none)

## DONE

- [x] Fix docs/code mismatch: README said 10s timeout and 500ms rate limit but code uses 30s and 2s
- [x] Remove 403 from isBroken() since 403 is handled separately in main loop
- [x] Fix --skip-403 help text to say it controls screen output, not file output
- [x] Fix inconsistent deduplication: HTML src links no longer silently deduped differently from markdown links
- [x] Reduce redirect noise: ignore trivial redirects (http->https, trailing slash)
- [x] Update go.mod placeholder module name to github.com/computerscienceiscool/gh-linkcheck
- [x] Uncomment output/ in .gitignore so generated files aren't tracked
- [x] Remove empty repos-to-check.md
- [x] Consolidate redundant doc files (GETTING_STARTED, INDEX, PROJECT_SUMMARY, QUICKSTART) into README

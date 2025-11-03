# Documentation Scraper

A single-threaded web crawler in Go that downloads documentation websites and converts them to markdown files with preserved internal linking.

## Features

- **Headless browser**: Uses Chrome/Chromium to render JavaScript-based sites (React, Vue, etc.)
- **Scope-aware crawling**: Stays within specified URL paths, never crawls above root
- **Smart HTML extraction**: Identifies main content areas, removes navigation/headers/footers
- **Markdown conversion**: Clean markdown with proper code blocks and heading hierarchy
- **Link rewriting**: Converts internal links to relative markdown file paths
- **Idempotent operations**: Only updates files when content actually changes
- **Progress tracking**: Real-time progress display with statistics
- **Respectful crawling**: Configurable delays between requests
- **Single-threaded**: Sequential processing to minimize server load

## Requirements

- Go 1.21 or later
- Chrome or Chromium installed on your system (for headless browser)

## Installation

```bash
# Clone the repository
git clone <repository-url>
cd docs_scraper

# Install dependencies
go mod download

# Build the binary
go build -o crawler
```

## Usage

### Basic Example

```bash
./crawler --url https://inngest.com/docs --output ./inngest-docs
```

### With All Options

```bash
./crawler \
  --url https://inngest.com/docs \
  --output ./docs \
  --delay 1s \
  --user-agent "DocCrawler/1.0" \
  --max-depth 5 \
  --exclude "/api-reference" \
  --verbose \
  --dry-run
```

## Command Line Options

| Flag | Default | Description |
|------|---------|-------------|
| `--url` | (required) | Root URL to crawl |
| `--output` | `./output` | Output directory for markdown files |
| `--delay` | `500ms` | Delay between requests (e.g., `1s`, `500ms`) |
| `--user-agent` | `DocCrawler/1.0` | User agent string for requests |
| `--max-depth` | `-1` | Maximum crawl depth (-1 for unlimited) |
| `--exclude` | `""` | Pattern to exclude from crawling |
| `--verbose` | `false` | Enable verbose logging |
| `--dry-run` | `false` | List URLs without downloading |
| `--force` | `false` | Force overwrite existing files |

## How It Works

1. **Browser Initialization**: Launches headless Chrome/Chromium instance
2. **URL Discovery**: Starts at root URL and discovers all internal links
3. **Scope Validation**: Ensures URLs stay within the specified path hierarchy
4. **JavaScript Rendering**: Uses headless browser to fully render React/Vue/JS-based pages
5. **Content Extraction**: Identifies main content using common selectors
6. **Markdown Conversion**: Converts rendered HTML to clean markdown
7. **Link Rewriting**: Transforms internal links to relative paths
8. **Idempotent Storage**: Only saves files that have changed

## Output Structure

All markdown files are saved in a flat structure with double underscores (`__`) replacing path separators:

```
output/
├── index.md                           # from /docs
├── getting-started.md                 # from /docs/getting-started
├── guides__index.md                   # from /docs/guides
├── guides__advanced.md                # from /docs/guides/advanced
├── features__inngest-functions.md    # from /docs/features/inngest-functions
```

## Examples

### Crawl with Depth Limit

```bash
./crawler --url https://example.com/docs --max-depth 3
```

### Exclude Certain Paths

```bash
./crawler --url https://example.com/docs --exclude "/changelog"
```

### Dry Run (See What Would Be Downloaded)

```bash
./crawler --url https://example.com/docs --dry-run
```

### Force Redownload Everything

```bash
./crawler --url https://example.com/docs --force
```

## URL Scope Rules

The crawler strictly enforces scope boundaries:

- ✅ **Allowed**: `https://inngest.com/docs/getting-started`
- ✅ **Allowed**: `https://inngest.com/docs/guides/advanced`
- ❌ **Blocked**: `https://inngest.com/pricing` (above root path)
- ❌ **Blocked**: `https://external-site.com/docs` (different domain)

## Output Example

```
Starting crawl of https://inngest.com/docs
Discovering pages...
Processing [1/127]: https://inngest.com/docs
Processing [2/127]: https://inngest.com/docs/getting-started
...
Crawl complete:
- 127 pages discovered
- 125 pages successfully processed
- 2 pages failed
- 43 pages updated, 82 unchanged
```

## Error Handling

- Individual page failures don't stop the entire crawl
- Errors are logged and summarized at the end
- HTTP timeouts, 404s, and parsing errors are handled gracefully

## Idempotency

The crawler compares content hashes before writing files:
- **New files**: Always written
- **Existing files**: Only updated if content changed
- **Unchanged files**: Skipped (preserves local modifications)
- **Force mode**: Overwrites everything regardless of changes

## Technical Details

### Dependencies

- `github.com/chromedp/chromedp` - Headless Chrome automation
- `github.com/PuerkitoBio/goquery` - jQuery-like HTML parsing
- `github.com/JohannesKaufmann/html-to-markdown` - HTML to Markdown conversion
- `golang.org/x/net/html` - HTML tokenization (transitive)

### Content Extraction Selectors

The crawler tries these selectors in order to find main content:
1. `main`
2. `article`
3. `[role='main']`
4. `.content`
5. `.main-content`
6. `#content`
7. `#main-content`
8. `.documentation`
9. `.docs-content`
10. `body` (fallback)

### Link Rewriting Logic

Internal links are converted to flat markdown filenames:
- `href="/docs/getting-started"` → `./getting-started.md`
- `href="/docs/guides/advanced"` → `./guides__advanced.md`
- `href="/docs/features/inngest-functions"` → `./features__inngest-functions.md`
- `href="https://external.com"` → unchanged (external links preserved)

## Limitations

- **Single-threaded**: Sequential processing may be slow for large sites
- **Browser overhead**: Headless browser is slower than simple HTTP requests but handles JS
- **Images**: External image URLs are preserved (not downloaded locally)
- **Authentication**: No support for authenticated pages
- **Rate limiting**: Basic delay-based throttling only
- **Chrome required**: Needs Chrome/Chromium installed on the system

## Future Enhancements

- [ ] Image downloading and local storage
- [ ] Sitemap.xml parsing for faster discovery
- [ ] Resume capability for interrupted crawls
- [ ] Robots.txt respect
- [ ] Concurrent crawling with configurable workers
- [ ] Custom content selectors via config file

## License

MIT License

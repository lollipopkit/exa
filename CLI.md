# Exa CLI

A command-line interface for the Exa API, enabling powerful search and content retrieval capabilities.

## Installation

### Build from source

```bash
# Clone the repository
git clone https://github.com/lollipopkit/exa.git
cd exa

# Build the CLI
make build

# Install system-wide (optional)
make install
```

### Build for multiple platforms

```bash
make build-all
```

This will build binaries for:
- Linux (AMD64, ARM64)
- macOS (Intel, Apple Silicon)
- Windows (AMD64)

## Usage

First, set your Exa API key as an environment variable:

```bash
export EXA_API_KEY="your-api-key-here"
```

Or use the `--api-key` flag with each command.

### Commands

#### Search

Search for content across the web:

```bash
# Basic search
exa search "machine learning trends 2024"

# With specific search type
exa search "climate change" --search-type neural

# Limit results
exa search "golang tutorials" --num-results 5

# Include/exclude domains
exa search "ai research" --include-domains arxiv.org,openai.com --exclude-domains spam.com

# Include full content
exa search "blockchain technology" --include-contents

# Output as JSON
exa search "space exploration" --output json
```

#### Contents

Retrieve full content for specific URLs or IDs:

```bash
# Get content for URLs
exa contents https://example.com https://another-site.com

# Get content by IDs
exa contents --ids id1,id2,id3

# Include highlights and summary
exa contents https://example.com --highlights --summary

# JSON output
exa contents https://example.com --output json
```

#### Similar

Find content similar to a URL, ID, or text:

```bash
# Find similar content to a URL
exa similar https://arxiv.org/abs/2301.07041

# Find similar content to text
exa similar "quantum computing breakthroughs in 2024"

# Find similar content by ID
exa similar content-id-here

# Include domains in search
exa similar https://example.com --include-domains techcrunch.com,venturebeat.com

# Include full content
exa similar https://example.com --include-contents
```

#### Answer

Get AI-generated answers with citations:

```bash
# Get answer to a question
exa answer "What are the latest developments in quantum computing?"

# Specify search type
exa answer "How does blockchain work?" --search-type neural

# Include full content in results
exa answer "What is machine learning?" --include-contents

# Limit number of sources
exa answer "Climate change impacts" --num-results 10
```

### Global Options

- `--api-key`: Your Exa API key (can also set `EXA_API_KEY` environment variable)
- `--base-url`: Custom API base URL (default: https://api.exa.ai)
- `--output`, `-o`: Output format (`table` or `json`, default: `table`)
- `--num-results`: Number of results to return (default: 10)
- `--search-type`: Search type (`neural`, `fast`, `auto`, `deep`, default: `neural`)

### Examples

#### Basic search with table output
```bash
exa search "artificial intelligence ethics"
```

#### Search with JSON output and full content
```bash
exa search "renewable energy" --output json --include-contents
```

#### Find similar content with domain filtering
```bash
exa similar https://techcrunch.com/example-post --include-domains venturebeat.com,wired.com
```

#### Get AI answer with citations
```bash
exa answer "What are the benefits of meditation?" --num-results 5
```

### Output Formats

#### Table (default)
Human-readable table format with truncated text for long content.

#### JSON
Full JSON response from the Exa API, useful for scripting and integration.

### Search Types

- `neural`: Advanced neural search (default)
- `fast`: Fast search for quick results
- `auto`: Automatic search type selection
- `deep`: Deep search with comprehensive results

### Cost Information

When using the paid Exa API, the CLI will display cost information for each query at the bottom of the output (in table format) or in the JSON response.

## Development

### Build

```bash
make build
```

### Test

```bash
make test
```

### Lint

```bash
make lint
```

### Format

```bash
make fmt
```

### Run all checks

```bash
make check
```

## Troubleshooting

### API Key Issues
Make sure your API key is set correctly:
```bash
export EXA_API_KEY="your-key"
# or use --api-key flag
exa search "query" --api-key "your-key"
```

### Build Issues
Make sure you have Go 1.20+ installed:
```bash
go version
```

### Rate Limits
The Exa API has rate limits. If you encounter rate limiting, consider:
- Reducing `--num-results`
- Using `--search-type fast` for quicker results
- Implementing retry logic in your scripts

## License

This project follows the same license as the main Exa Go library.
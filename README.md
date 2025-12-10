## JSManager

A high-performance Go tool for discovering and extracting JavaScript files from domains. JSManager aggregates results from multiple reconnaissance tools and verifies JavaScript URLs in parallel.

## Features

- 🚀 **Parallel Processing**: Process up to 50 domains concurrently (configurable)
- ⚡ **Fast Tool Execution**: Runs 4 JS discovery tools in parallel for each domain
- 🔍 **Multi-Tool Discovery**: Combines results from `subjs`, `getJS`, `jscrawler`, and `jsluice`
- ✅ **URL Verification**: Validates JavaScript URLs with HTTP status code checks
- 🎯 **Smart Filtering**: Removes duplicates and non-JS files
- 📤 **Real-time Output**: Prints discovered URLs immediately as they're found

## Prerequisites

Before using JSManager, ensure you have the following tools installed:

### Required Tools
- [httpx](https://github.com/projectdiscovery/httpx) - HTTP toolkit
- [subjs](https://github.com/lc/subjs) - Fetches JavaScript files from webpages
- [getJS](https://github.com/003random/getJS) - Extracts JavaScript files
- [jscrawler](https://github.com/rix4uni/jscrawler) - JavaScript file crawler
- [jsluice](https://github.com/BishopFox/jsluice) - Extract URLs from JavaScript
- [jq](https://stedolan.github.io/jq/) - JSON processor

**Note: You don't have to install these tools if GarudRecon is installed in your system**

## Installation

### Install via Go
```bash
go install github.com/rix4uni/jsmanager@latest
```

### Download Prebuilt Binaries
```bash
wget https://github.com/rix4uni/jsmanager/releases/download/v0.0.1/jsmanager-linux-amd64-0.0.1.tgz
tar -xvzf jsmanager-linux-amd64-0.0.1.tgz
rm -rf jsmanager-linux-amd64-0.0.1.tgz
mv jsmanager ~/go/bin/jsmanager
```

Or download the [latest release](https://github.com/rix4uni/jsmanager/releases) for your platform.

### Compile from Source
```bash
git clone --depth 1 https://github.com/rix4uni/jsmanager.git
cd jsmanager; go install
```

## Usage

### Basic Usage

**Single domain:**
```yaml
echo "example.com" | jsmanager
```

**Multiple domains from file:**
```yaml
cat domains.txt | jsmanager
```

**Single Url:**
```yaml
echo "https://developer.nvidia.com/6g-program" | jsmanager
```

**Multiple Urls from file:**
```yaml
cat urls.txt | jsmanager
```

### Advanced Usage
**With subfiner:**
```
echo "example.com" | subfinder -duc -silent | jsmanager
```

**Check nuclei exposures:**
```
echo "example.com" | subfinder -duc -silent | jsmanager | nuclei -duc -silent -tags exposures
```


## Command-Line Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--concurrent` | `-c` | `50` | Number of domains to process concurrently |
| `--silent` |  |  | Silent mode |
| `--version` |  |  | Print the version of the tool and exit |

## How It Works

1. **Domain Resolution**: Uses `httpx` to resolve and validate input domains
2. **Parallel Discovery**: Runs 4 tools simultaneously for each domain:
   - `subjs` - Extracts JS files from HTML
   - `getJS` - Discovers JavaScript endpoints
   - `jscrawler` - Crawls for JavaScript files
   - `jsluice` - Extracts URLs from JavaScript code
3. **Filtering**: Removes `.json` files and keeps only `.js` files
4. **Verification**: Validates URLs with `httpx` (HTTP 200 status code)
5. **Deduplication**: Ensures each URL is output only once
6. **Output**: Prints verified JavaScript URLs to stdout in real-time

## Output Format

The tool outputs one JavaScript URL per line to stdout:
```
https://example.com/assets/main.js
https://example.com/static/bundle.min.js
https://cdn.example.com/jquery.js
```

## Architecture

```
Input (stdin) → Domain Queue
                     ↓
        [Concurrent Workers (50 default)]
                     ↓
        ┌────────────┴────────────┐
        │    Process Each Domain   │
        │  ┌──────────────────┐   │
        │  │  httpx (verify)  │   │
        │  └────────┬─────────┘   │
        │           ↓              │
        │  ┌────────────────────┐ │
        │  │  Parallel Tools:   │ │
        │  │  - subjs           │ │
        │  │  - getJS           │ │
        │  │  - jscrawler       │ │
        │  │  - jsluice + jq    │ │
        │  └────────┬───────────┘ │
        │           ↓              │
        │  ┌────────────────────┐ │
        │  │  Filter .js files  │ │
        │  └────────┬───────────┘ │
        │           ↓              │
        │  ┌────────────────────┐ │
        │  │ httpx verify (200) │ │
        │  └────────┬───────────┘ │
        └───────────┴──────────────┘
                     ↓
            Global Deduplication
                     ↓
            Output (stdout)
```

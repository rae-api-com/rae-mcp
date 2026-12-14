# RAE Model Context Protocol (MCP) Server
[![Trust Score](https://archestra.ai/mcp-catalog/api/badge/quality/rae-api-com/rae-mcp)](https://archestra.ai/mcp-catalog/rae-api-com__rae-mcp)

This repository contains an implementation of a Model Context Protocol (MCP) server for the Royal Spanish Academy (RAE) API. It allows language models to interact with RAE's dictionary and linguistic resources.

## Requirements

- Go 1.21+

## Installation

```bash
git clone https://github.com/rae-api-com/rae-mpc.git
cd rae-mpc
go build
```

## Usage

### Command Line Arguments

Run the server with stdio transport (for integration with LLMs):

```bash
./rae-mpc --transport stdio
```

Or run it as an SSE server:

```bash
./rae-mpc --transport sse --port 8080
```

### Available Tools

The MCP server exposes the following tools to LLMs:

1. `search` - Search RAE API for information
   - Parameters:
     - `query` (required): The search query
     - `lang` (optional): Language code (default: "es")

2. `get_word_info` - Get detailed information about a word
   - Parameters:
     - `word` (required): The word to look up
     - `lang` (optional): Language code (default: "es")

3. `get_daily_word` - Get the word of the day

4. `get_random_word` - Get a random word
   - Parameters:
     - `min_length` (optional): Minimum length of the word
     - `max_length` (optional): Maximum length of the word

5. `search_lemario` - List the lemmas that match a pattern, a length and a difficulty
   - Parameters:
     - `pattern` (optional): `_` or `?` is one character and `*` any run of characters (`c_s_`, `*ción`)
     - `length` (optional): Exact number of letters
     - `difficulty` (optional): `easy`, `medium`, `hard` or `very_hard`
     - `limit` (optional): Lemmas per page (default 100, at most 1000)
     - `offset` (optional): Lemmas to skip

6. `word_exists` - Tell whether the dictionary has each word, inflected forms included
   - Parameters:
     - `words` (required): Words to check, at most 100

## Integration with LLMs

This MCP server can be integrated with language models that support the Model Context Protocol, allowing them to access RAE's linguistic resources for improved Spanish language capabilities.

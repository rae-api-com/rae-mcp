package main

import (
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rae-api-com/go-rae"
	"github.com/rs/zerolog"
)

var (
	client = rae.New()
)

// RaeMCPServer represents the MCP server for RAE API
type RaeMCPServer struct {
	server *server.MCPServer
}

// Updated NewRaeMCPServer function with all tools
func NewRaeMCPServer(logger zerolog.Logger) *RaeMCPServer {
	mcpServer := server.NewMCPServer(
		"rae-api-mcp",
		"1.0.0",
		server.WithResourceCapabilities(true, true),
		server.WithPromptCapabilities(true),
		server.WithToolCapabilities(true),
	)

	// Register existing RAE API tool
	mcpServer.AddTool(mcp.NewTool("get_word_info",
		mcp.WithDescription("Get detailed information about a word from RAE API"),
		mcp.WithString("word",
			mcp.Description("The word to look up"),
			mcp.Required(),
		),
	), newHandleGetWordInfoTool(logger))

	// Register new Daily Word tool
	mcpServer.AddTool(mcp.NewTool("get_daily_word",
		mcp.WithDescription("Get the word of the day from RAE dictionary"),
	), newHandleGetDailyWordTool(logger))

	// Register new Random Word tool
	mcpServer.AddTool(mcp.NewTool("get_random_word",
		mcp.WithDescription("Get a random word from RAE dictionary"),
		mcp.WithNumber("min_length",
			mcp.Description("Minimum length of the random word"),
		),
		mcp.WithNumber("max_length",
			mcp.Description("Maximum length of the random word"),
		),
	), newHandleGetRandomWordTool(logger))

	mcpServer.AddTool(mcp.NewTool("search_lemario",
		mcp.WithDescription(
			"List the lemmas of the RAE dictionary that match a pattern, a length and a difficulty. "+
				"Useful for crosswords and word games",
		),
		mcp.WithString("pattern",
			mcp.Description(
				"Shape of the word: '_' or '?' is one character and '*' any run of characters, "+
					"e.g. 'c_s_' or '*ción'. Tildes are ignored",
			),
		),
		mcp.WithNumber("length",
			mcp.Description("Exact number of letters"),
		),
		mcp.WithString("difficulty",
			mcp.Description("Usage frequency band of the word"),
			mcp.Enum("easy", "medium", "hard", "very_hard"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Lemmas per page (default 100, at most 1000)"),
		),
		mcp.WithNumber("offset",
			mcp.Description("Lemmas to skip"),
		),
	), newHandleSearchLemarioTool(logger))

	mcpServer.AddTool(mcp.NewTool("word_exists",
		mcp.WithDescription(
			"Tell whether the RAE dictionary has each word, inflected forms included. "+
				"Returns the official spelling and whether the word is a lemma",
		),
		mcp.WithArray("words",
			mcp.Description("Words to check, at most 100"),
			mcp.WithStringItems(),
			mcp.Required(),
		),
	), newHandleWordExistsTool(logger))

	return &RaeMCPServer{
		server: mcpServer,
	}
}

// ServeSSE creates and returns an SSE server
func (s *RaeMCPServer) ServeSSE(addr string) *server.SSEServer {
	return server.NewSSEServer(s.server,
		server.WithBaseURL(fmt.Sprintf("http://%s", addr)),
	)
}

// ServeStdio serves the MCP server over stdio
func (s *RaeMCPServer) ServeStdio() error {
	return server.ServeStdio(s.server)
}

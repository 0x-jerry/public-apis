package mcp

import (
	"public-apis/internal/config"
	"public-apis/internal/lib/browser"

	"github.com/mark3labs/mcp-go/server"
)

type Handler struct {
	cfg     *config.Config
	browser *browser.Manager
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		cfg:     cfg,
		browser: browser.New(cfg),
	}
}

func NewServer(cfg *config.Config) *server.MCPServer {
	h := NewHandler(cfg)

	s := server.NewMCPServer(
		"public-apis",
		"1.0.0",
	)

	RegisterHTMLToMarkdown(s, h)
	RegisterSearch(s, h)

	return s
}

func Truncate(s string, offset, limit int) string {
	if offset > len(s) {
		return ""
	}
	result := s[offset:]
	if limit > 0 && len(result) > limit {
		result = result[:limit] + "\n\n... (truncated)"
	}
	return result
}

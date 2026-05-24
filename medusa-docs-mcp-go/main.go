// medusa-docs-mcp-go is an MCP server that provides local Medusa.js documentation
// via tools for AI assistants. It is a production-ready port of the Node.js version.
package main

import (
	"log/slog"
	"os"

	"github.com/medusa-docs-mcp-go/internal/config"
	"github.com/medusa-docs-mcp-go/internal/docloader"
	mcpserver "github.com/medusa-docs-mcp-go/internal/mcp"
	"github.com/medusa-docs-mcp-go/internal/search"
	"github.com/medusa-docs-mcp-go/internal/tools"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	docLoader := docloader.NewDocLoader(cfg)
	sections := docLoader.LoadSections()

	searchEngine := search.NewSearchEngine(sections, cfg.SearchDefaults)

	toolRegistry := tools.NewToolRegistry()

	searchTool, searchHandler := tools.CreateSearchDocsTool(searchEngine, cfg)
	toolRegistry.Register(searchTool, searchHandler)

	getSectionTool, getSectionHandler := tools.CreateGetSectionTool(sections)
	toolRegistry.Register(getSectionTool, getSectionHandler)

	listSectionsTool, listSectionsHandler := tools.CreateListSectionsTool(sections, cfg)
	toolRegistry.Register(listSectionsTool, listSectionsHandler)

	server := mcpserver.NewMedusaDocsServer(cfg, toolRegistry)

	slog.Info("Medusa Docs MCP Server starting on stdio")
	if err := server.Start(); err != nil {
		slog.Error("Server error", "error", err)
		os.Exit(1)
	}
}

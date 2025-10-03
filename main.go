package main

import (
	"log"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "kiwi-mcp-server",
		Version: "1.0.0",
	}, nil)

	mcp.AddTool(server, AnalyzeDefinition(), AnalyzeHandler)
	mcp.AddTool(server, SimilarityDefinition(), SimilarityHandler)

	handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		Stateless: true,
	})

	if err := http.ListenAndServe(":5100", handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

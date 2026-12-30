// via54Design — 设计模板引擎 + 叙事引擎
// Copyright (C) 2026  via54 (veawho)
//
// This file is part of via54Design and is licensed under the
// via54Lab Source-Available Network-Copyleft License v1.0
// (Anti-Claude-Code Edition). See the LICENSE file in the repository
// root for the full terms: both the network-copyleft condition and the
// non-severable exclusion clause apply. This is a custom source-available
// license; it is not an OSI-approved license.

// SPDX-License-Identifier: MIT OR LicenseRef-via54Lab-SAL-Copyleft-NoClaudeCode-1.0

package mcp

import (
	"context"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/veawho/via54Design/internal/media"
	"github.com/veawho/via54Design/internal/narrate"
	"github.com/veawho/via54Design/internal/pattern"
	"github.com/veawho/via54Design/internal/quality"
	"github.com/veawho/via54Design/internal/template"
)

type Server struct {
	mcp     *server.MCPServer
	engine  *template.Engine
	baseDir string
}

func New(baseDir string) (*Server, error) {
	eng, err := template.NewEngine(baseDir)
	if err != nil {
		return nil, fmt.Errorf("engine init: %w", err)
	}
	s := &Server{mcp: server.NewMCPServer("via54Design", "0.2.0"), engine: eng, baseDir: baseDir}
	s.registerTools()
	return s, nil
}

func (s *Server) registerTools() {
	s.mcp.AddTool(mcp.NewTool("compose_template",
		mcp.WithTitleAnnotation("Compose HTML page from templates"),
		mcp.WithDescription(`Compose a standalone HTML page from one layout, one color scheme and one font pair of the built-in registry.

Behavior: pure computation over the local YAML templates. The generated HTML is returned as the tool result text and nothing is written to disk, so no file is created or overwritten and repeated calls are safe. 'layout', 'color' and 'font' must be existing template IDs; an unknown ID fails with "Compose failed: ...", which is why list_templates should be called first when an ID is not known. 'title' only sets the page's title text (default 'via54Design').

Returns: the complete HTML document as text. Save it yourself if you need a file.

Usage: use this to build a page from scratch. Use extract_patterns when you already have an HTML page and want its design system, quality_check to audit HTML (yours or this tool's output) against the quality gate, and list_templates to discover valid IDs.`),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithString("layout", mcp.Required(), mcp.Description("Layout template ID from the registry (see list_templates, category layouts). Required; an unknown ID fails the call.")),
		mcp.WithString("color", mcp.Required(), mcp.Description("Color scheme ID from the registry (see list_templates, category color_schemes). Required.")),
		mcp.WithString("font", mcp.Required(), mcp.Description("Font pair ID from the registry (see list_templates, category typography). Required.")),
		mcp.WithString("title", mcp.Description("Page title text injected into the layout. Optional, defaults to 'via54Design'; no effect on file naming.")),
	), s.handleCompose)

	s.mcp.AddTool(mcp.NewTool("quality_check",
		mcp.WithTitleAnnotation("HTML quality gate"),
		mcp.WithDescription(`Run the local quality gate over an HTML document and return a readable report.

Input resolution: 'html' is either a readable file path or inline HTML. The tool reads the path first and silently falls back to treating the argument as markup when the read fails, so a mistyped path is analysed as HTML instead of raising an error.

Behavior: read-only and deterministic - no file is created, modified or deleted, and repeated calls return the same report.

Verdict semantics: FAIL when at least one error-severity issue exists; WARNING when there are more than two warnings and no errors; otherwise PASS. The report lists the verdict, size / CSS-block / line counts, issue totals per severity, and every error and warning with its category and message (info issues are counted but not listed).

Usage: use it as the pre-delivery gate after compose_template or after hand-editing HTML. Use extract_patterns to pull a design system out of HTML, compose_template to generate HTML, and list_templates to look up IDs - none of those validate quality.`),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithString("html", mcp.Required(), mcp.Description("Readable HTML file path, or the HTML markup itself. A path that cannot be read is silently treated as markup, not reported as an error.")),
	), s.handleQuality)

	s.mcp.AddTool(mcp.NewTool("extract_patterns",
		mcp.WithTitleAnnotation("Extract design system from HTML"),
		mcp.WithDescription(`Extract the design system of an HTML document - color palette, typography, layout types and section count, animation complexity, size metrics - and return it as a text report that embeds a ready-to-paste YAML template.

Behavior: 'html' is either a readable file path or inline HTML, resolved exactly as in quality_check (path first, inline fallback). Read-only: nothing is written to disk and no template is registered - the YAML only appears inside the report text, so copy it out yourself to keep it. 'name' is only the label used as the YAML template name (default 'unnamed').

Returns: up to six dominant palette entries with frequencies, display/body fonts, layout types, section count, animation complexity, line/image/SVG counts, and the full YAML block.

Usage: use it when an existing page is the source of truth and you want a reusable template from it. Use compose_template to render a page from existing template IDs, quality_check to validate HTML, and list_templates to see which IDs already exist.`),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithString("html", mcp.Required(), mcp.Description("Readable HTML file path, or the HTML markup itself; same resolution order as quality_check (path first, markup fallback).")),
		mcp.WithString("name", mcp.Description("Label used as the YAML template name inside the report text. Optional, defaults to 'unnamed'; it creates and registers nothing.")),
	), s.handlePattern)

	s.mcp.AddTool(mcp.NewTool("list_templates",
		mcp.WithTitleAnnotation("List registry templates"),
		mcp.WithDescription(`List every template in the local registry, grouped into layouts, color_schemes, typography and narratology; each entry shows its ID and human-readable name.

Behavior: a pure read of the registry directory - no file is written, nothing is mutated, no network access, and the call is cheap to repeat. There is no pagination and no filtering, and the order of the category blocks is not guaranteed.

Returns: plain text, one block per category. These IDs are exactly the values compose_template accepts for layout/color/font, and the narratology IDs are what narrate accepts as its model.

Usage: call this first whenever a template ID is unknown. Use compose_template to render (it fails on unknown IDs rather than guessing), quality_check to validate HTML, and narrate to turn a story seed into a narrative scaffold.`),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleList)

	s.mcp.AddTool(mcp.NewTool("trace_image",
		mcp.WithTitleAnnotation("Trace image to SVG"),
		mcp.WithDescription(`Vectorise a raster image - typically a photo or scan of handwriting/calligraphy - into an SVG.

Side effects (the only tool here that writes to disk): VTracer writes an SVG next to the input as <input>.svg when 'output' is omitted, or moves it to the exact 'output' path when given, overwriting any existing file at that path. On first use it also downloads the VTracer binary (about 1 MB) from its GitHub release into .via54/bin/ under the current working directory, so a cold start needs network access; later calls reuse the cached binary. Nothing else is created or deleted.

Returns: a success line with the final SVG path plus the first ~2000 characters of the SVG source. The file on disk holds the complete document, so read it when you need the full payload.

Usage: only for raster-to-vector conversion of artwork; there is no alternative vectoriser in this server. For non-image input use compose_template (HTML pages), extract_patterns (design systems) or narrate (narrative scaffolds).`),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
		mcp.WithString("input", mcp.Required(), mcp.Description("Readable local image path (JPG/PNG). Required; the file is only read.")),
		mcp.WithString("output", mcp.Description("Optional SVG destination path. Omitted = <input>.svg next to the input; when given, the SVG is moved there and an existing file at that path is overwritten.")),
	), s.handleTrace)

	s.mcp.AddTool(mcp.NewTool("narrate",
		mcp.WithTitleAnnotation("Generate narrative scaffold"),
		mcp.WithDescription(`Turn a one-sentence story seed into a narrative scaffold using a narratology model from the local registry.

Parameters: 'seed' is the single sentence the story grows from. 'model' is a narratology template ID (default 'three-act'); the registry ships three-act, heros-journey, problem-solution, cognitive-arc and cinematic-epic, and list_templates returns the authoritative list. 'duration' is the target video length in seconds (default 30; zero or negative falls back to 30) and only scales the per-beat time budget.

Behavior: pure computation over the YAML model - no file, image or asset is written, nothing is overwritten, and the same arguments always return the same scaffold.

Returns: rendered Markdown with the model name and description, an expanded-outline prompt, an LLM prompt, the beat skeleton, a Fountain screenplay draft and the storyboard table.

Usage: use it when the deliverable is a time-based narrative or script. Use compose_template when the deliverable is a static HTML page, extract_patterns to mine an existing page's design system, and quality_check to validate HTML.`),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithString("seed", mcp.Required(), mcp.Description("One-sentence story premise, for example 'A lighthouse keeper finds a message from the future'. Drives beat content and the prompts.")),
		mcp.WithString("model", mcp.Description("Narratology model ID (see list_templates, category narratology). Optional, defaults to 'three-act'.")),
		mcp.WithString("duration", mcp.Description("Target video duration in seconds. Optional, defaults to 30; values <= 0 fall back to 30 and only the per-beat time budget changes.")),
	), s.handleNarrate)

}

func (s *Server) handleCompose(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.Params.Arguments
	result, err := s.engine.Compose(getArg[string](args, "layout"), getArg[string](args, "color"), getArg[string](args, "font"), getArgDefault(args, "title", "via54Design"))
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Compose failed: %v", err)), nil
	}
	return mcp.NewToolResultText(result.HTML), nil
}

func (s *Server) handleQuality(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	htmlArg := getArg[string](req.Params.Arguments, "html")
	var htmlContent string
	if data, err := os.ReadFile(htmlArg); err == nil {
		htmlContent = string(data)
	} else {
		htmlContent = htmlArg
	}
	report := quality.CheckHTML(htmlContent)
	result := fmt.Sprintf("Quality Gate: **%s**\n\n", report.Verdict)
	result += fmt.Sprintf("- Size: %d bytes / %d CSS blocks / %d lines\n", report.HTMLSize, report.CSSBlocks, report.TotalLines)
	result += fmt.Sprintf("- Issues: %d errors / %d warnings / %d info\n\n", report.Summary["error"], report.Summary["warning"], report.Summary["info"])
	for _, iss := range report.Issues {
		if iss.Severity == "info" {
			continue
		}
		icon := map[string]string{"error": "❌", "warning": "⚠️"}[iss.Severity]
		result += fmt.Sprintf("%s [%s] %s\n", icon, iss.Category, iss.Message)
	}
	return mcp.NewToolResultText(result), nil
}

func (s *Server) handlePattern(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	htmlArg := getArg[string](req.Params.Arguments, "html")
	name := getArgDefault(req.Params.Arguments, "name", "unnamed")
	var htmlContent string
	if data, err := os.ReadFile(htmlArg); err == nil {
		htmlContent = string(data)
	} else {
		htmlContent = htmlArg
	}
	p, yaml := pattern.ExtractFromHTML(htmlContent, name)
	result := fmt.Sprintf("## Pattern: %s\n\n", name)
	result += fmt.Sprintf("### Colors (%d unique)\n", p.Colors.TotalUnique)
	for _, c := range p.Colors.Palette[:min(6, len(p.Colors.Palette))] {
		result += fmt.Sprintf("- %s (freq=%d)\n", c.Hex, c.Freq)
	}
	result += fmt.Sprintf("\n### Typography\n- Display: %s\n- Body: %s\n", p.Fonts.Display, p.Fonts.Body)
	result += fmt.Sprintf("\n### Layout\n- Types: %v\n- Sections: %d\n", p.Layout.Types, p.Layout.Sections)
	result += fmt.Sprintf("\n### Animation: %s\n", p.Animations.Complexity)
	result += fmt.Sprintf("\n### Metrics\n- %d lines, %d images, %d SVGs\n", p.Metrics.TotalLines, p.Metrics.ImageCount, p.Metrics.SVGCount)
	result += fmt.Sprintf("\n### YAML Template\n```yaml\n%s\n```\n", yaml)
	return mcp.NewToolResultText(result), nil
}

func (s *Server) handleList(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	all := s.engine.Registry.ListAll()
	result := ""
	for cat, entries := range all {
		result += fmt.Sprintf("\n### %s\n", cat)
		for _, e := range entries {
			result += fmt.Sprintf("- `%s` — %s\n", e.ID, e.Name)
		}
	}
	return mcp.NewToolResultText(result), nil
}

func (s *Server) ServeStdio() error { return server.ServeStdio(s.mcp) }

// ServeHTTP 启动 HTTP/SSE 传输模式 (用于远程 MCP 访问)
func (s *Server) ServeHTTP(addr string) error {
	// mcp-go 的 SSE 传输
	sseServer := server.NewSSEServer(s.mcp, server.WithBaseURL("http://"+addr))
	fmt.Fprintf(os.Stderr, "via54-mcp SSE endpoint: http://%s/sse\n", addr)
	return sseServer.Start(addr)
}

func getArg[T any](args any, key string) T {
	if m, ok := args.(map[string]interface{}); ok {
		if v, ok := m[key]; ok {
			if vt, ok := v.(T); ok {
				return vt
			}
		}
	}
	var zero T
	return zero
}
func (s *Server) handleTrace(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	input := getArg[string](req.Params.Arguments, "input")
	output := getArgDefault(req.Params.Arguments, "output", "")
	svgPath, err := media.TraceImage(input, nil)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Trace failed: %v", err)), nil
	}
	if output != "" {
		os.Rename(svgPath, output)
		svgPath = output
	}
	// Read SVG content
	data, _ := os.ReadFile(svgPath)
	return mcp.NewToolResultText(fmt.Sprintf("✅ SVG generated: %s\n\n```svg\n%s\n```", svgPath, string(data[:min(len(data), 2000)]))), nil
}

func getArgDefault(args any, key string, def string) string {
	if m, ok := args.(map[string]interface{}); ok {
		if v, ok := m[key]; ok {
			if vt, ok := v.(string); ok && vt != "" {
				return vt
			}
		}
	}
	return def
}

func (s *Server) handleNarrate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	seed := getArg[string](req.Params.Arguments, "seed")
	model := getArgDefault(req.Params.Arguments, "model", "three-act")
	durRaw := getArg[float64](req.Params.Arguments, "duration")
	dur := int(durRaw)
	if dur <= 0 {
		dur = 30
	}

	scaffold, err := narrate.GenerateScaffold(seed, model, dur, s.baseDir)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Narrate failed: %v", err)), nil
	}

	md, err := scaffold.RenderMarkdown()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Render failed: %v", err)), nil
	}
	return mcp.NewToolResultText(md), nil
}

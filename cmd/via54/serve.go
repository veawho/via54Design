// via54Design — 设计模板引擎 + 叙事引擎
// Copyright (C) 2026  via54 (veawho)
//
// This file is part of via54Design and is licensed under the
// via54Lab Source-Available Network-Copyleft License v1.0
// (Anti-Claude-Code Edition). See the LICENSE file in the repository
// root for the full terms: both the network-copyleft condition and the
// non-severable exclusion clause apply. This is a custom source-available
// license; it is not an OSI-approved license.
//
// SPDX-License-Identifier: MIT OR LicenseRef-via54Lab-SAL-Copyleft-NoClaudeCode-1.0

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/veawho/via54Design/internal/mcp"
	"github.com/veawho/via54Design/internal/util"
)

func cmdServe() {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	httpAddr := fs.String("http", "", "HTTP 监听地址 (如 :8080)")
	metricsMode := fs.Bool("metrics", false, "Phase D: 启用 /metrics + /debug/pprof (Prometheus 文本格式 + stdlib pprof)")
	if err := fs.Parse(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "flag error: %v\n", err)
		os.Exit(1)
	}

	srv, err := mcp.New(util.FindBaseDir())
	if err != nil {
		fmt.Fprintf(os.Stderr, "MCP 失败: %v\n", err)
		os.Exit(1)
	}

	if *httpAddr != "" {
		if *metricsMode {
			fmt.Fprintf(os.Stderr, "via54-mcp HTTP server (Phase D: metrics+pprof) on %s\n", *httpAddr)
			if err := srv.ServeWithMetrics(*httpAddr); err != nil {
				fmt.Fprintf(os.Stderr, "HTTP 错误: %v\n", err)
				os.Exit(1)
			}
		} else {
			fmt.Fprintf(os.Stderr, "via54-mcp HTTP server on %s\n", *httpAddr)
			if err := srv.ServeHTTP(*httpAddr); err != nil {
				fmt.Fprintf(os.Stderr, "HTTP 错误: %v\n", err)
				os.Exit(1)
			}
		}
	} else {
		fmt.Fprintf(os.Stderr, "via54Design MCP Server (stdio)...\n")
		if err := srv.ServeStdio(); err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			os.Exit(1)
		}
	}
}

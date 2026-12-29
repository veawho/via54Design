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

package main

import (
	"flag"
	"fmt"
	"github.com/veawho/via54Design/internal/quality"
	"os"
)

func cmdQuality() {
	fs := flag.NewFlagSet("quality", flag.ExitOnError)
	htmlFile := fs.String("html", "", "HTML 文件路径")
	verbose := fs.Bool("verbose", false, "显示 info")
	fs.Parse(os.Args[2:])
	if *htmlFile == "" {
		fmt.Fprintln(os.Stderr, "请指定 --html")
		os.Exit(1)
	}
	data, _ := os.ReadFile(*htmlFile)
	report := quality.New(string(data)).RunAllV2()
	fmt.Printf("\n=== 质量门禁: %s ===\n", report.Verdict)
	fmt.Printf("文件: %d bytes | CSS块: %d | 行: %d\n", report.HTMLSize, report.CSSBlocks, report.TotalLines)
	fmt.Printf("问题: %d 错误 / %d 警告 / %d 信息\n\n", report.Summary["error"], report.Summary["warning"], report.Summary["info"])
	for _, iss := range report.Issues {
		if iss.Severity == "info" && !*verbose {
			continue
		}
		icon := map[string]string{"error": "❌", "warning": "⚠️", "info": "ℹ️"}[iss.Severity]
		fmt.Printf("  %s [%s] %s\n", icon, iss.Category, iss.Message)
	}
}

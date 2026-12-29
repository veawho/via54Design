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
	"github.com/veawho/via54Design/internal/pattern"
	"os"
)

func cmdPattern() {
	fs := flag.NewFlagSet("pattern", flag.ExitOnError)
	htmlFile := fs.String("html", "", "HTML 文件路径")
	name := fs.String("name", "unnamed", "作品名称")
	fs.Parse(os.Args[2:])
	if *htmlFile == "" {
		fmt.Fprintln(os.Stderr, "请指定 --html")
		os.Exit(1)
	}
	data, _ := os.ReadFile(*htmlFile)
	p, yaml := pattern.ExtractFromHTML(string(data), *name)
	fmt.Printf("\n=== 模式提取: %s ===\n", *name)
	fmt.Printf("  🎨 %d colors | 📐 %v | 🎞️ %s\n", p.Colors.TotalUnique, p.Layout.Types, p.Animations.Complexity)
	fmt.Printf("  🔤 Display: %s  Body: %s\n", p.Fonts.Display, p.Fonts.Body)
	fmt.Printf("\n─── YAML 候选 ───\n%s\n", yaml)
}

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
	"fmt"
	"github.com/veawho/via54Design/internal/template"
	"os"
	"strings"
)

func cmdList() {
	eng, err := template.NewEngine(baseDir())
	if err != nil {
		fmt.Fprintf(os.Stderr, "失败: %v\n", err)
		os.Exit(1)
	}
	for cat, entries := range eng.Registry.ListAll() {
		fmt.Printf("\n=== %s ===\n", cat)
		// 叙事学分组显示
		if cat == "narratology" {
			fmt.Println("  ── guides ──")
			for _, e := range entries {
				if e.Category == "narratology/guide" || e.Category == "" {
					fmt.Printf("    %-32s %s\n", e.ID, e.Name)
				}
			}
			fmt.Println("  ── models ──")
			for _, e := range entries {
				if e.Category == "narratology/model" {
					extra := ""
					if len(e.Tags) > 0 {
						extra = fmt.Sprintf("  [%s]", strings.Join(e.Tags, ", "))
					}
					fmt.Printf("    %-32s %s%s\n", e.ID, e.Name, extra)
				}
			}
			continue
		}
		for _, e := range entries {
			fmt.Printf("  %-32s %s\n", e.ID, e.Name)
		}
	}
}

// ─── Narrate (叙事引擎) ───

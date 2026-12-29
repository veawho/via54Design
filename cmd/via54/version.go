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
	"os"
	"runtime"
	"strings"

	"github.com/veawho/via54Design/internal/wasm"
)

// Version 通过 ldflags 注入 (Makefile: -ldflags "-X main.Version=...")
// 默认 "dev" (未注入时) 避免暴露 v0.3.0 之类的旧硬编码
var Version = "dev"

func cmdVersion() {
	// --help / -h 在父命令层 (CLI 惯例)
	if len(os.Args) >= 3 && (os.Args[2] == "--help" || os.Args[2] == "-h") {
		fmt.Println("用法: via54 version")
		fmt.Println()
		fmt.Println("显示当前 via54Design 版本号、Go runtime 和 WASM 引擎状态。")
		fmt.Println()
		fmt.Println("Flags:")
		fmt.Println("  --help, -h    显示本帮助")
		fmt.Println()
		fmt.Println("Version 通过 ldflags 注入 (main.Version), 未注入时为 \"dev\"。")
		os.Exit(0)
	}
	fmt.Printf("via54Design %s\n", Version)
	fmt.Printf("Go: %s %s/%s\n", strings.TrimPrefix(runtime.Version(), "go"), runtime.GOOS, runtime.GOARCH)
	we := wasm.NewEngine(baseDir())
	if we.Available() {
		fmt.Println("WASM: ✅ via54-engine loaded")
	} else {
		fmt.Println("WASM: ❌ (cd hack/wasm && bash build.sh)")
	}
	fmt.Println("Lang: Go + Rust (WASM optional)")
}

// ─── Template ───

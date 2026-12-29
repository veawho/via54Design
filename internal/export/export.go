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

package export

// RenderResult Playwright 渲染结果
type RenderResult struct {
	VideoPath string
	PDFPath   string
	ThumbPath string
	Duration  int
	Width     int
	Height    int
}

// TTSResult 语音合成结果
type TTSResult struct {
	AudioPath  string
	DurationMs int
	CharCount  int
}

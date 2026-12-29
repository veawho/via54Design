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

// via54Design — JSON 结构化导出
// 从叙事 scaffold 或 HTML 提取结构化 scene 数据
package export

import (
	"encoding/json"
	"os"
)

// SceneData 结构化场景数据
type SceneData struct {
	Title       string            `json:"title"`
	Voiceover   string            `json:"voiceover"`
	Body        string            `json:"body"`
	Mood        string            `json:"mood"`
	BeatName    string            `json:"beat_name"`
	SceneNo     int               `json:"scene_no"`
	TotalScenes int               `json:"total_scenes"`
	Duration    int               `json:"duration_seconds"`
	Timing      SceneTiming       `json:"timing"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type SceneTiming struct {
	StartSec int `json:"start_sec"`
	EndSec   int `json:"end_sec"`
}

// ExportJSON 导出场景数据为 JSON 文件
func ExportJSON(scenes []SceneData, outputPath string) error {
	data, err := json.MarshalIndent(map[string]interface{}{
		"version":      "1.0",
		"total_scenes": len(scenes),
		"scenes":       scenes,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(outputPath, data, 0644)
}

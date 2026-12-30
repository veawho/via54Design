// SPDX-License-Identifier: MIT OR LicenseRef-via54Lab-SAL-Copyleft-NoClaudeCode-1.0
package prompt

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// NegativeBank 平台特定负面词库
var NegativeBank = map[string][]string{
	"midjourney": {
		"blurry, low quality, distorted, deformed, ugly, bad anatomy",
		"extra limbs, missing fingers, bad hands",
		"watermark, signature, text, logo",
		"oversaturated, underexposed, noise, grainy",
	},
	"kling": {
		"jittery, shaky, unstable motion, flickering",
		"distorted face, bad expression, unnatural movement",
		"watermark, text overlay, logo",
	},
	"jimeng": {
		"模糊, 变形, 畸形, 崩坏, 低质量",
		"多余肢体, 手指错误, 水印, 文字",
		"过度饱和, 噪点, 压缩痕迹",
	},
	"gemini": {
		"blurry, distorted, low quality, bad anatomy",
		"watermark, text, signature",
		"overexposed, noise, artifacts",
	},
	"flux2": {
		"blurry, low resolution, jpeg artifacts, watermark, signature",
		"deformed hands, extra fingers, distorted anatomy, bad typography",
		"oversaturated, plastic skin, unnatural lighting",
	},
	"wan22": {
		"flickering, jittery motion, frame tearing, morphing artifacts",
		"blurry, low quality, distorted face, extra limbs",
		"watermark, subtitle overlay, logo, static freeze",
	},
	"qwen_image": {
		"garbled text, misspelled letters, broken typography, messy layout",
		"blurry, low quality, jpeg artifacts, watermark, signature",
		"distorted anatomy, extra fingers, oversaturated",
	},
	"ltx2": {
		"audio-video desync, jittery camera, frame tearing, flickering",
		"blurry, low resolution, morphing artifacts, distorted face",
		"watermark, subtitle overlay, logo, static freeze",
	},
}

func loadTemplate(platform, baseDir string) *PromptTemplate {
	candidates := []string{
		filepath.Join(baseDir, "templates", "prompts", platform+".yaml"),
		filepath.Join(baseDir, "templates", "prompts", platform+".yml"),
	}
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var t PromptTemplate
		if err := yaml.Unmarshal(data, &t); err == nil && t.ID != "" {
			return &t
		}
	}
	return nil
}

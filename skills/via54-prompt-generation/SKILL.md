---
name: via54-prompt-generation
description: Use when generating structured AI image or video prompts across 17 platforms using via54Design CLI, 4 narrative models, 26 visual dimensions, and Chinese-to-English visual breakdown workflows.
license: MIT
metadata:
  author: veawho
  version: 3.1.0
  tags: prompt-engineering midjourney flux kling veo via54design visual
---

# via54-prompt-generation — 17-Platform AI Image & Video Prompt Engine

> **中文摘要**: via54-prompt-generation — 17 平台 AI 绘图与视频提示词引擎。Use when generating structured AI image or video prompts across 17 platforms using via54Design CLI, 4 narrative models, 26 visual dimensions, and Chinese-to-English visual breakdown workflows.

## When to Use

- Turning Chinese text briefs or reference images into production AI image/video prompts aligned to platform token limits (17 platforms via `via54Design`).
- Building structured storyboard sequences with 4 narrative models and 26 visual control dimensions.
- Applying compliance guardrails for medical/brand visual communications.

## When NOT to Use

- Do NOT use for autonomous scientific research or statistical plots (use `via54-sciforge`).
- Do NOT use for SVG logo/icon packaging pipelines (use `via54-brand-pipeline`).
- Do NOT use for clinical literature retrieval (use `via54-medit`).

## 4-Step Workflow

- **Text-only Flow (A)**: Brief -> 3 distinct composition directions -> User selection -> Final English prompt + Chinese structural breakdown.
- **Image + Text Flow (B)**: Reference image + brief -> Vision description -> Chinese breakdown + 2 compliance/strategy confirmation points -> Final English prompt.

## Tool Integration (`via54Design`)

```bash
via54 prompt --scene "<brief>" --platform midjourney
via54 narrate --seed "<concept>" --model three-act --duration 10 --format json
via54 prompt list
```

> **中文注释**: 17 平台 token 字限、4 大叙事模型与 26 维度详表已拆分至 `references/`，按需加载以控制上下文预算。

See `references/platforms-and-narrative.md` and `references/vision-to-english.md`.

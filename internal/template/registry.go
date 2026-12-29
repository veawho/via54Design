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

package template

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"

	"github.com/veawho/via54Design/internal/util"
)

type Registry struct {
	BaseDir string
	Data    *TemplateRegistry
}

func NewRegistry(baseDir string) (*Registry, error) {
	r := &Registry{BaseDir: baseDir}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Registry) load() error {
	candidates := []string{
		filepath.Join(r.BaseDir, "templates", "registry.yaml"),
		filepath.Join(r.BaseDir, "core", "template-registry.yaml"),
		filepath.Join(r.BaseDir, "template-registry.yaml"),
	}
	var data []byte
	var err error
	for _, path := range candidates {
		data, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("register not found: %w", err)
	}
	r.Data = &TemplateRegistry{}
	return yaml.Unmarshal(data, r.Data)
}

func (r *Registry) ResolveLayout(id string) (string, error) {
	return r.resolve(r.Data.Layouts, id)
}

func (r *Registry) ResolveColorScheme(id string) (string, error) {
	return r.resolve(r.Data.ColorSchemes, id)
}

func (r *Registry) ResolveTypography(id string) (string, error) {
	return r.resolve(r.Data.Typography, id)
}

func (r *Registry) ResolveNarratology(id string) (string, error) {
	return r.resolve(r.Data.Narratology, id)
}

func (r *Registry) resolve(entries []RegistryEntry, id string) (string, error) {
	for _, e := range entries {
		if e.ID == id {
			for _, base := range []string{r.BaseDir, filepath.Join(r.BaseDir, "templates")} {
				p := filepath.Join(base, e.File)
				if _, err := os.Stat(p); err == nil {
					return p, nil
				}
			}
			return "", util.WrapNotFound(nil, "template file not found: %s", e.File)
		}
	}
	return "", util.WrapNotFound(nil, "template not found: %s", id)
}

func (r *Registry) ListAll() map[string][]RegistryEntry {
	return map[string][]RegistryEntry{
		"layouts":       r.Data.Layouts,
		"color_schemes": r.Data.ColorSchemes,
		"typography":    r.Data.Typography,
		"narratology":   r.Data.Narratology,
	}
}

func (r *Registry) ListNarratology() []RegistryEntry {
	return r.Data.Narratology
}

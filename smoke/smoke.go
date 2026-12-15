// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Netflow UAB (Surfshark)

// Package smoke is the smallest module the shared workflows can lint, test,
// build and release. It exists so that dausos-ci tests itself.
package smoke

// Build names what the shared workflows produce.
type Build struct {
	Version string
}

func (b *Build) Name() string {
	return "smoke " + b.Version
}

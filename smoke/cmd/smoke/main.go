// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Netflow UAB (Surfshark)

// Command smoke prints its name; the build script runs it once.
package main

import (
	"fmt"

	"github.com/surfshark/dausos-ci/smoke"
)

func main() {
	b := &smoke.Build{Version: "dev"}
	fmt.Println(b.Name())
}

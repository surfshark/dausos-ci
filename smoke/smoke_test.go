// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Netflow UAB (Surfshark)

package smoke

import "testing"

func TestName(t *testing.T) {
	b := &Build{Version: "v0"}
	if got := b.Name(); got != "smoke v0" {
		t.Fatalf("Name() = %q", got)
	}
}

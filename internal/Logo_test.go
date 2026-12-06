// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteLogoRestoresFrameworkBanner(t *testing.T) {
	var output bytes.Buffer
	if err := writeLogo(&output); err != nil {
		t.Fatal(err)
	}
	banner := output.String()
	if !strings.Contains(banner, "\x1b[1;40;33m") || !strings.HasSuffix(banner, "\x1b[0m\n\n") {
		t.Fatal("framework logo is missing its terminal color sequence")
	}
	if lines := strings.Count(banner, "\n"); lines != 12 {
		t.Fatalf("framework logo has %d newlines, want 12", lines)
	}
	for _, fragment := range []string{"@@@@@@@", "!!! !!@!!", ":: :: :"} {
		if !strings.Contains(banner, fragment) {
			t.Errorf("framework logo is missing %q", fragment)
		}
	}
}

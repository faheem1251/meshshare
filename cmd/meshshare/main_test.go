package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"help"}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("Expected exit code 0, got %d", code)
	}

	if !strings.Contains(stdout.String(), "MeshShare") {
		t.Errorf("Expected MeshShare in output")
	}

	if stderr.Len() != 0 {
		t.Errorf("Expected no error output")
	}
}

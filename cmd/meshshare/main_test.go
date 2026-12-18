package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommands(t *testing.T) {
	type TestCase struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}

	usage := "MeshShare - P2P File Sharing Engine\n" +
		"Commands: create, seed, download, help\n"

	tests := []TestCase{
		{
			name:       "help command",
			args:       []string{"help"},
			wantCode:   0,
			wantStdout: usage,
			wantStderr: "",
		},
		{
			name:       "no arguments",
			args:       []string{},
			wantCode:   0,
			wantStdout: usage,
			wantStderr: "",
		},
		{
			name:       "unknown command",
			args:       []string{"invalid"},
			wantCode:   2,
			wantStdout: "",
			wantStderr: "Unknown command\n",
		},
		{
			name:       "missing filename",
			args:       []string{"create"},
			wantCode:   1,
			wantStdout: "",
			wantStderr: "usage: meshshare create <filename>\n",
		},
		{
			name:       "too many arguments",
			args:       []string{"create", "a.txt", "b.txt"},
			wantCode:   1,
			wantStdout: "",
			wantStderr: "usage: meshshare create <filename>\n",
		},
		{
			name:       "missing seed args",
			args:       []string{"seed"},
			wantCode:   1,
			wantStdout: "",
			wantStderr: "usage: meshshare seed [flags] FILE\n",
		},
		{
			name:       "missing download args",
			args:       []string{"download"},
			wantCode:   1,
			wantStdout: "",
			wantStderr: "usage: meshshare download [flags] MANIFEST\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := run(tt.args, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("exit code: want %d, got %d",
					tt.wantCode, code)
			}

			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout: want %q, got %q",
					tt.wantStdout, stdout.String())
			}

			if stderr.String() != tt.wantStderr {
				t.Errorf("stderr: want %q, got %q",
					tt.wantStderr, stderr.String())
			}
		})
	}
}

func TestCreateValidFile(t *testing.T) {
	dir := t.TempDir()

	path := filepath.Join(dir, "sample.txt")

	data := []byte("Hello MeshShare")

	err := os.WriteFile(path, data, 0644)

	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"create", path}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}

	expected := "File name: sample.txt\n" +
		"File size: 15 bytes\n"

	if stdout.String() != expected {
		t.Errorf("stdout: want %q, got %q",
			expected, stdout.String())
	}

	if stderr.Len() != 0 {
		t.Errorf("unexpected error: %q", stderr.String())
	}
}

func TestCreateMissingFile(t *testing.T) {
	dir := t.TempDir()

	path := filepath.Join(dir, "missing.txt")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"create", path}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}

	if !strings.Contains(stderr.String(), "cannot access file") {
		t.Errorf("unexpected error: %q", stderr.String())
	}

	if stdout.Len() != 0 {
		t.Errorf("expected empty stdout")
	}
}

func TestCreateDirectory(t *testing.T) {
	dir := t.TempDir()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"create", dir}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}

	if stderr.String() != "path must be a regular file\n" {
		t.Errorf("unexpected error: %q", stderr.String())
	}

	if stdout.Len() != 0 {
		t.Errorf("expected empty stdout")
	}
}

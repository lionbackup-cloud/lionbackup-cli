package partnerutils

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSafeFilename(t *testing.T) {
	tests := []struct {
		description string
		suggested   string
		expected    string
	}{
		{"plain name", "lionbackup-avv-2026-12-22.pdf", "lionbackup-avv-2026-12-22.pdf"},
		{"empty", "", "fallback.pdf"},
		{"blank", "  ", "fallback.pdf"},
		{"path traversal", "../../etc/passwd", "fallback.pdf"},
		{"absolute path", "/etc/passwd", "fallback.pdf"},
		{"windows path", `..\evil.exe`, "fallback.pdf"},
		{"dot", ".", "fallback.pdf"},
		{"dot dot", "..", "fallback.pdf"},
		{"hidden file", ".bashrc", "fallback.pdf"},
		{"nul byte", "a\x00b.pdf", "fallback.pdf"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got := SafeFilename(tt.suggested, "fallback.pdf")
			if got != tt.expected {
				t.Fatalf("SafeFilename(%q) = %q, want %q", tt.suggested, got, tt.expected)
			}
		})
	}
}

func TestOutputPath(t *testing.T) {
	if got := OutputPath("out/x.pdf", "server.pdf", "f.pdf"); got != "out/x.pdf" {
		t.Fatalf("explicit output: got %q", got)
	}

	if got := OutputPath("", "server.pdf", "f.pdf"); got != "server.pdf" {
		t.Fatalf("suggested name: got %q", got)
	}

	if got := OutputPath("", "", "f.pdf"); got != "f.pdf" {
		t.Fatalf("fallback: got %q", got)
	}
}

func TestWriteDownload(t *testing.T) {
	tests := []struct {
		description string
		existing    []byte
		force       bool
		wantErr     bool
		wantContent string
	}{
		{description: "new file", wantContent: "new"},
		{description: "existing file without force", existing: []byte("old"), wantErr: true, wantContent: "old"},
		{description: "existing file with force", existing: []byte("old content"), force: true, wantContent: "new"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "doc.pdf")
			if tt.existing != nil {
				if err := os.WriteFile(path, tt.existing, 0o600); err != nil {
					t.Fatalf("prepare: %v", err)
				}
			}

			err := WriteDownload(path, []byte("new"), tt.force, PublicFileMode)
			if (err != nil) != tt.wantErr {
				t.Fatalf("WriteDownload() error = %v, wantErr %v", err, tt.wantErr)
			}

			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read back: %v", err)
			}

			if string(got) != tt.wantContent {
				t.Fatalf("content = %q, want %q", got, tt.wantContent)
			}
		})
	}

	t.Run("new file is 0644", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "doc.pdf")
		if err := WriteDownload(path, []byte("x"), false, PublicFileMode); err != nil {
			t.Fatalf("WriteDownload: %v", err)
		}

		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat: %v", err)
		}

		// The umask may take bits away, never add them.
		if info.Mode().Perm()&^0o644 != 0 {
			t.Fatalf("mode = %v", info.Mode().Perm())
		}
	})

	for _, force := range []bool{false, true} {
		t.Run(fmt.Sprintf("secret file is 0600, overwritten %v", force), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "wizard.zip")

			if force {
				if err := os.WriteFile(path, []byte("old"), 0o644); err != nil { //nolint:gosec // the case under test
					t.Fatalf("prepare: %v", err)
				}
			}

			if err := WriteDownload(path, []byte("x"), force, SecretFileMode); err != nil {
				t.Fatalf("WriteDownload: %v", err)
			}

			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("stat: %v", err)
			}

			if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
				t.Errorf("mode = %v", info.Mode().Perm())
			}
		})
	}

	t.Run("missing directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing", "doc.pdf")
		if err := WriteDownload(path, []byte("x"), false, PublicFileMode); err == nil {
			t.Fatal("expected an error")
		}
	})
}

func TestCheckOverwrite(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "doc.pdf")

	if err := os.WriteFile(existing, []byte("x"), 0o600); err != nil {
		t.Fatalf("prepare: %v", err)
	}

	tests := []struct {
		description string
		path        string
		force       bool
		wantErr     bool
	}{
		{description: "empty path", path: ""},
		{description: "new file", path: filepath.Join(dir, "new.pdf")},
		{description: "existing file", path: existing, wantErr: true},
		{description: "existing file with force", path: existing, force: true},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := CheckOverwrite(tt.path, tt.force)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CheckOverwrite() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEmptyAsNull(t *testing.T) {
	if EmptyAsNull("") != nil {
		t.Fatal("empty text must become nil")
	}

	if EmptyAsNull("x") != "x" {
		t.Fatal("text must stay")
	}
}

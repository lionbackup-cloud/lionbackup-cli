// Package partnerutils holds what several partner commands share: the
// organization flag and writing a downloaded file.
package partnerutils

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// OrganizationIdFlag names the partner organization of every partner command.
	OrganizationIdFlag = "organization-id"
	// OrganizationIdUsage is the help text of OrganizationIdFlag.
	OrganizationIdUsage = "ID of the partner organization"

	// PublicFileMode is for documents and packages without a secret in them.
	PublicFileMode fs.FileMode = 0o644
	// SecretFileMode is for a package that carries an installation code.
	SecretFileMode fs.FileMode = 0o600
)

// SafeFilename returns the base name of a file name the API suggested, or
// fallback when it is empty or no plain file name.
func SafeFilename(suggested, fallback string) string {
	name := strings.TrimSpace(suggested)
	if name == "" || strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) {
		return fallback
	}

	name = filepath.Base(name)
	if name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return fallback
	}

	return name
}

// OutputPath returns the path a download is written to: the given path, or
// else the suggested file name in the current directory.
func OutputPath(output, suggested, fallback string) string {
	if output != "" {
		return output
	}

	return SafeFilename(suggested, fallback)
}

// CheckOverwrite fails when path names an existing file and force is not set,
// so that a command can refuse before it downloads. An empty path passes.
func CheckOverwrite(path string, force bool) error {
	if path == "" || force {
		return nil
	}

	_, err := os.Stat(path)
	if err == nil {
		return existsError(path)
	}

	return nil
}

func existsError(path string) error {
	return fmt.Errorf("file %q already exists: pass --force to overwrite it, or choose another path with --output", path)
}

// WriteDownload writes body to path. Without force, an existing file is left
// alone and an error returned.
func WriteDownload(path string, body []byte, force bool, mode fs.FileMode) (err error) {
	flag := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if force {
		flag = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}

	f, err := os.OpenFile(path, flag, mode) //nolint:gosec // the path is the caller's choice
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return existsError(path)
		}

		return fmt.Errorf("create %q: %w", path, err)
	}

	defer func() {
		closeErr := f.Close()
		if err == nil && closeErr != nil {
			err = fmt.Errorf("close %q: %w", path, closeErr)
		}
	}()

	// The mode above is only for a new file; an overwritten one keeps its own.
	if force && mode == SecretFileMode {
		err = f.Chmod(mode)
		if err != nil {
			return fmt.Errorf("restrict the permissions of %q: %w", path, err)
		}
	}

	_, err = f.Write(body)
	if err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}

	return nil
}

// EmptyAsNull turns an empty text into a JSON null, which clears a field.
func EmptyAsNull(s string) any {
	if s == "" {
		return nil
	}

	return s
}

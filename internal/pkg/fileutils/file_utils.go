package fileutils

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// WriteToFile writes the given content to a file.
// If the file already exists, it will be overwritten.
func WriteToFile(outputFileName, content string) (err error) {
	fo, err := os.Create(outputFileName)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}

	defer func() {
		tempErr := fo.Close()
		if tempErr != nil {
			if err != nil {
				err = fmt.Errorf("%w; close output file: %w", err, tempErr)
			} else {
				err = fmt.Errorf("close output file: %w", tempErr)
			}
		}
	}()

	_, err = fo.WriteString(content)
	if err != nil {
		return fmt.Errorf("write content to output file: %w", err)
	}

	return err
}

// ReadFileIfExists reads the contents of a file and returns it as a string, along with a boolean indicating if the file exists.
// If the file does not exist, it returns an empty string, false and no error.
// If the file exists but cannot be read, it returns an error.
func ReadFileIfExists(filePath string) (contents string, exists bool, err error) {
	_, err = os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", true, err
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", true, fmt.Errorf("read file: %w", err)
	}

	return string(content), true, nil
}

// CopyFile copies the contents of a file to another file.
// If the destination file already exists, it will be overwritten.
func CopyFile(src, dst string) (err error) {
	contents, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read source file: %w", err)
	}

	err = WriteToFile(dst, string(contents))
	if err != nil {
		return fmt.Errorf("write destination file: %w", err)
	}

	return nil
}

// TemporarySuffix ends the name of the file WriteFileAtomic writes first:
// <name>.<random>.tmp. One stays behind when the process is killed meanwhile.
const TemporarySuffix = ".tmp"

// WriteFileAtomic replaces the file at path as a whole: a reader, or a crash,
// meets either the old content or the new one. A symbolic link stays one, its
// target is replaced. A file that can be written but not replaced, because it is
// mounted on its own or its folder is read-only, is written in place.
func WriteFileAtomic(path string, content []byte, perm os.FileMode) error {
	target, err := filepath.EvalSymlinks(path)
	if err == nil {
		path = target
	}

	err = replaceFile(path, content, perm)
	if err == nil || !cannotReplace(err) {
		return err
	}

	f, errOpen := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, perm)
	if errOpen != nil {
		return err
	}

	_, errWrite := f.Write(content)

	return errors.Join(errWrite, f.Close())
}

// cannotReplace tells a folder or mount that does not allow a replacement from
// errors such as a full disk, where writing in place would destroy the old file.
func cannotReplace(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EBUSY) || errors.Is(err, syscall.EROFS)
}

func replaceFile(path string, content []byte, perm os.FileMode) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*"+TemporarySuffix)
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}

	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	_, err = tmp.Write(content)
	if err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}

	err = tmp.Chmod(perm)
	if err != nil {
		return fmt.Errorf("set permissions: %w", err)
	}

	err = tmp.Sync()
	if err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}

	err = tmp.Close()
	if err != nil {
		return fmt.Errorf("close temporary file: %w", err)
	}

	err = os.Rename(tmp.Name(), path)
	if err != nil {
		return fmt.Errorf("replace file: %w", err)
	}

	return nil
}

package velo

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"runtime"
	"strings"
	"syscall"
)

// The checks in this file read the file system, so their result depends on
// the machine and can change between two calls. They match go-playground/validator
// v10.30.5. A relative path is relative to the working directory.

// File reports whether s names an existing entry that is not a directory.
func File(s string) bool {
	info, err := os.Stat(s)
	return err == nil && !info.IsDir()
}

// Dir reports whether s names an existing directory.
func Dir(s string) bool {
	info, err := os.Stat(s)
	return err == nil && info.IsDir()
}

// FilePath reports whether s names an existing entry that is not a
// directory, or text that could name a file: it is not blank, does not end
// with the path separator, and os.Stat does not reject it as invalid.
func FilePath(s string) bool {
	info, err := os.Stat(s)
	if err == nil {
		return !info.IsDir()
	}
	if strings.TrimSpace(s) == "" || strings.HasSuffix(s, string(os.PathSeparator)) {
		return false
	}
	return statPath(err)
}

// DirPath reports whether s names an existing directory, or text that could
// name a directory: it is not blank, ends with the path separator, and
// os.Stat does not reject it as invalid.
func DirPath(s string) bool {
	info, err := os.Stat(s)
	if err == nil && info.IsDir() {
		return true
	}
	if strings.TrimSpace(s) == "" || err != nil && !statPath(err) {
		return false
	}
	return strings.HasSuffix(s, string(os.PathSeparator))
}

// statPath reports whether an os.Stat error leaves the path text valid. An
// invalid argument, such as a NUL byte, makes it invalid. Other errors, such
// as a missing entry, do not. os.Stat returns only *fs.PathError, so other
// errors are not expected.
func statPath(err error) bool {
	var pathErr *fs.PathError
	return errors.As(err, &pathErr) && !errors.Is(pathErr.Err, syscall.EINVAL)
}

// UnixSocketExists reports whether s names an existing Unix domain socket.
// On Linux, a name that starts with "@" is an abstract socket, which must
// appear in /proc/net/unix. It is always false on Windows.
func UnixSocketExists(s string) bool {
	if runtime.GOOS == "windows" || s == "" {
		return false
	}
	if runtime.GOOS == "linux" && s[0] == '@' {
		return abstractSocketExists(s)
	}
	info, err := os.Stat(s)
	return err == nil && info.Mode().Type() == fs.ModeSocket
}

func abstractSocketExists(s string) bool {
	file, err := os.Open("/proc/net/unix")
	if err != nil {
		return false
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	// The first line is the header.
	if !scanner.Scan() {
		return false
	}
	for scanner.Scan() {
		// The path is the last field of a line with at least 8 fields.
		if fields := strings.Fields(scanner.Text()); len(fields) >= 8 && fields[len(fields)-1] == s {
			return true
		}
	}
	return false
}

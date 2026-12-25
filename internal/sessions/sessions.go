package sessions

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Session struct {
	Name string
	Exec string
	Type string // "X11" or "Wayland"
	Path string
}

func (s Session) FilterValue() string {
	return s.Name
}

func (s Session) Title() string {
	return s.Name
}

func (s Session) Description() string {
	return s.Type + " session • " + s.Exec
}

func (s Session) String() string {
	return s.Name
}

func LoadSessions() ([]Session, error) {
	// Default paths
	paths := []string{
		"/usr/share/xsessions",
		"/usr/share/wayland-sessions",
		"/run/current-system/sw/share/xsessions",
		"/run/current-system/sw/share/wayland-sessions",
	}
	return loadSessionsFromPaths(paths)
}

func loadSessionsFromPaths(paths []string) ([]Session, error) {
	var sessions []Session

	for _, basePath := range paths {
		err := filepath.Walk(basePath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip errors
			}
			if !strings.HasSuffix(path, ".desktop") {
				return nil
			}

			session, err := parseDesktopFile(path)
			if err != nil {
				return nil
			}
			sessions = append(sessions, session)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return sessions, nil
}

// parseDesktopFile reads the [Desktop Entry] group of a session file. It returns
// an error for an entry that the Desktop Entry Specification says not to show.
func parseDesktopFile(path string) (Session, error) {
	file, err := os.Open(path)
	if err != nil {
		return Session{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var name, execLine, tryExec, sessionType string
	var hidden, noDisplay bool
	otherGroup := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			otherGroup = line != "[Desktop Entry]"
			continue
		}
		if otherGroup {
			continue // e.g. [Desktop Action ...] has its own Name and Exec
		}
		key, value, _ := strings.Cut(line, "=")
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "Name":
			name = value
		case "Exec":
			execLine = value
		case "TryExec":
			tryExec = value
		case "Hidden":
			hidden = value == "true"
		case "NoDisplay":
			noDisplay = value == "true"
		}
	}

	if hidden || noDisplay {
		return Session{}, fmt.Errorf("%s is marked Hidden or NoDisplay", path)
	}
	// A bare name is looked up in the greeter's own PATH. Without a PATH (greetd
	// with source_profile = false) that says nothing, so keep the entry.
	if tryExec != "" && (filepath.IsAbs(tryExec) || os.Getenv("PATH") != "") {
		if _, err := exec.LookPath(tryExec); err != nil {
			return Session{}, fmt.Errorf("%s: TryExec: %w", path, err)
		}
	}

	if strings.Contains(path, "xsessions") {
		sessionType = "X11"
	} else {
		sessionType = "Wayland"
	}

	return Session{
		Name: name,
		Exec: execLine,
		Type: sessionType,
		Path: path,
	}, nil
}

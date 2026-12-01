package api

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/piruntime"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const dataAppVersion = "0.1.0"

type DataService struct {
	dirs       app.Dirs
	db         *sql.DB
	redactor   *app.Redactor
	chooseSave func(defaultName string) (string, error)
	openPath   func(path string) error
	piVersion  func() string
}

func NewDataService(
	dirs app.Dirs, db *sql.DB, redactor *app.Redactor,
) *DataService {
	return &DataService{
		dirs:       dirs,
		db:         db,
		redactor:   redactor,
		chooseSave: chooseSavePath,
		openPath:   openWithSystem,
		piVersion:  readPiVersion,
	}
}

func chooseSavePath(defaultName string) (string, error) {
	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("file dialog is unavailable")
	}
	return app.Dialog.SaveFile().
		AddFilter("Zip", "*.zip").
		SetFilename(defaultName).
		PromptForSingleSelection()
}

func openWithSystem(path string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", path)
	case "windows":
		command = exec.Command("explorer", path)
	default:
		command = exec.Command("xdg-open", path)
	}
	return command.Start()
}

func readPiVersion() string {
	version, err := piruntime.PiVersion()
	if err != nil || version == "" {
		return "unavailable"
	}
	return version
}

func (s *DataService) OpenDataDir() error {
	return s.openPath(s.dirs.Root)
}

func (s *DataService) ExportData() (string, error) {
	name := fmt.Sprintf("ateam-export-%s.zip", time.Now().Format("20060102-150405"))
	destination, err := s.chooseSave(name)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(destination) == "" {
		return "", nil
	}

	snapshot, err := s.snapshotDatabase()
	if err != nil {
		return "", err
	}
	defer os.Remove(snapshot)

	file, err := os.Create(destination)
	if err != nil {
		return "", err
	}
	archive := zip.NewWriter(file)
	fail := func(err error) (string, error) {
		archive.Close()
		file.Close()
		os.Remove(destination)
		return "", err
	}

	if err := addFileToZip(archive, snapshot, "ateam.db"); err != nil {
		return fail(err)
	}
	for _, directory := range []struct {
		path    string
		archive string
	}{
		{s.dirs.Avatars, "avatars"},
		{s.dirs.Backgrounds, "backgrounds"},
		{s.dirs.Sessions, "pi/sessions"},
	} {
		if err := addDirToZip(archive, directory.path, directory.archive); err != nil {
			return fail(err)
		}
	}
	schemaVersion, _ := store.SchemaVersion(s.db)
	manifest, _ := json.MarshalIndent(map[string]any{
		"appVersion":    dataAppVersion,
		"schemaVersion": schemaVersion,
		"exportedAt":    time.Now().UTC().Format(time.RFC3339),
		"includes":      []string{"ateam.db", "avatars", "backgrounds", "pi/sessions"},
	}, "", "  ")
	if err := addBytesToZip(archive, "manifest.json", manifest); err != nil {
		return fail(err)
	}
	if err := archive.Close(); err != nil {
		file.Close()
		os.Remove(destination)
		return "", err
	}
	if err := file.Close(); err != nil {
		os.Remove(destination)
		return "", err
	}
	return destination, nil
}

func (s *DataService) ExportDiagnostics() (string, error) {
	name := fmt.Sprintf(
		"ateam-diagnostics-%s.zip", time.Now().Format("20060102-150405"),
	)
	destination, err := s.chooseSave(name)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(destination) == "" {
		return "", nil
	}

	file, err := os.Create(destination)
	if err != nil {
		return "", err
	}
	archive := zip.NewWriter(file)
	fail := func(err error) (string, error) {
		archive.Close()
		file.Close()
		os.Remove(destination)
		return "", err
	}

	schemaVersion, _ := store.SchemaVersion(s.db)
	diagnostics, _ := json.MarshalIndent(map[string]any{
		"appVersion":    dataAppVersion,
		"piVersion":     s.piVersion(),
		"schemaVersion": schemaVersion,
		"os":            runtime.GOOS,
		"arch":          runtime.GOARCH,
		"goVersion":     runtime.Version(),
		"exportedAt":    time.Now().UTC().Format(time.RFC3339),
	}, "", "  ")
	if err := addBytesToZip(archive, "diagnostics.json", diagnostics); err != nil {
		return fail(err)
	}
	logPath := filepath.Join(s.dirs.Root, "ateam.log")
	for _, candidate := range []string{
		logPath, logPath + ".1", logPath + ".2", logPath + ".3",
	} {
		content, err := os.ReadFile(candidate)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fail(err)
		}
		if err := addBytesToZip(
			archive, "logs/"+filepath.Base(candidate),
			[]byte(s.redactor.Redact(string(content))),
		); err != nil {
			return fail(err)
		}
	}
	if err := archive.Close(); err != nil {
		file.Close()
		os.Remove(destination)
		return "", err
	}
	if err := file.Close(); err != nil {
		os.Remove(destination)
		return "", err
	}
	return destination, nil
}

func (s *DataService) snapshotDatabase() (string, error) {
	path, err := os.CreateTemp("", "ateam-export-*.db")
	if err != nil {
		return "", err
	}
	snapshot := path.Name()
	path.Close()
	os.Remove(snapshot)

	escaped := strings.ReplaceAll(snapshot, "'", "''")
	if _, err := s.db.Exec(`VACUUM INTO '` + escaped + `'`); err != nil {
		return "", err
	}
	return snapshot, nil
}

func addFileToZip(archive *zip.Writer, path, name string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = name
	header.Method = zip.Deflate
	writer, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(writer, file)
	return err
}

func addDirToZip(archive *zip.Writer, dir, prefix string) error {
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		return addFileToZip(
			archive, path, filepath.ToSlash(filepath.Join(prefix, relative)),
		)
	})
}

func addBytesToZip(archive *zip.Writer, name string, content []byte) error {
	writer, err := archive.Create(name)
	if err != nil {
		return err
	}
	_, err = writer.Write(content)
	return err
}

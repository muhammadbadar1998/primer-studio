// Command progress-gen publishes the six working documents as JSON for the
// Engineering progress page.
package main

import (
	"encoding/json"
	"flag"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/muhammadbadar1998/primer-studio/internal/progress"
)

func main() {
	work := flag.String("work", ".kilo/work", "directory holding the six working documents")
	out := flag.String("out", "web/progress-data.json", "output JSON path")
	repo := flag.String("repo", "https://github.com/muhammadbadar1998/primer-studio", "repository URL used for raw document links")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			if attr.Key == slog.TimeKey {
				attr.Key = "ts"
			}
			return attr
		},
	}))

	sources := make([]progress.Source, 0, len(progress.DocSpecs))
	for _, spec := range progress.DocSpecs {
		path := filepath.Join(*work, spec.File)
		body, err := os.ReadFile(path)
		if err != nil {
			logger.Error("progress_read_failed", "component", "progress", "event", "progress_read_failed", "file", path, "err", err)
			os.Exit(1)
		}
		sources = append(sources, progress.Source{
			Key:     spec.Key,
			Body:    body,
			Updated: updatedAt(path),
		})
	}

	report := progress.Build(sources, time.Now(), *repo)
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		logger.Error("progress_encode_failed", "component", "progress", "event", "progress_encode_failed", "err", err)
		os.Exit(1)
	}
	data = append(data, '\n')

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		logger.Error("progress_write_failed", "component", "progress", "event", "progress_write_failed", "out", *out, "err", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		logger.Error("progress_write_failed", "component", "progress", "event", "progress_write_failed", "out", *out, "err", err)
		os.Exit(1)
	}

	logger.Info("progress_generated", "component", "progress", "event", "progress_generated",
		"out", *out, "bytes", len(data), "docs", len(report.Docs), "milestones", len(report.Milestones))
}

// updatedAt prefers the last commit that touched the document and falls back
// to the file modification time for untracked or uncommitted edits.
func updatedAt(path string) time.Time {
	status, err := exec.Command("git", "status", "--porcelain", "--", path).Output()
	if err == nil && strings.TrimSpace(string(status)) != "" {
		if info, statErr := os.Stat(path); statErr == nil {
			return info.ModTime()
		}
	}
	if out, gitErr := exec.Command("git", "log", "-1", "--format=%cI", "--", path).Output(); gitErr == nil {
		if t, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(string(out))); parseErr == nil {
			return t
		}
	}
	if info, statErr := os.Stat(path); statErr == nil {
		return info.ModTime()
	}
	return time.Time{}
}

// Command studio opens Harbor in Trogon Studio or exports its saved scene.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/trogonengine/harbor/studio/authoring"
	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/tools/editor/studio"
	"github.com/trogonengine/trogon/tools/editor/workspace/project"
)

func main() {
	runtime.LockOSThread()
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Resolve tools and source from the launching workspace. An opened scene
// can never choose the code to build or the packager to execute.
func moduleDir(name string) (string, error) {
	b, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", name).Output()
	if err != nil {
		return "", fmt.Errorf("locate %s in the Go workspace: %w", name, err)
	}
	dir := strings.TrimSpace(string(b))
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("no local source for %s in this workspace", name)
	}
	return dir, nil
}

func run() error {
	var cfg studio.Config
	var build playerBuild
	flag.BoolVar(&build.steam, "steam", false, "export Steam ZIPs with external art packs for SteamPipe")
	flag.StringVar(&build.source, "game", "", "trusted Harbor source directory (default from Go workspace)")
	flag.StringVar(&build.packager, "packager", "", "trusted desktop.py path for ZIP exports (default from Go workspace)")
	flag.StringVar(&build.target, "target", runtime.GOOS+"-"+runtime.GOARCH, "platform settings for Play and export, and desktop ZIP target")
	out := flag.String("export", "", "write a new .json stage or .zip desktop game and exit")
	flag.StringVar(&cfg.Project, "project", "", "project directory (default project inside Harbor)")
	flag.StringVar(&cfg.Profile, "profile", "", "named project profile")
	flag.StringVar(&cfg.Scenes, "scene", "", "scene file relative to the project")
	flag.Uint64Var(&cfg.PreviewMaxMemoryBytes, "preview-memory", 0, "Linux memory limit for the preview process")
	flag.BoolVar(&cfg.Recover, "recover", false, "recover unsaved edits in Studio")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flag.Arg(0))
	}
	var err error
	if build.source == "" {
		build.source, err = moduleDir("github.com/trogonengine/harbor")
	} else {
		build.source, err = filepath.Abs(build.source)
	}
	if err != nil {
		return err
	}
	if cfg.Project == "" {
		cfg.Project = filepath.Join(build.source, "project")
	}
	cfg.ProjectSettings, err = project.ReadProfile(cfg.Project, cfg.Profile)
	if err != nil {
		return err
	}
	if cfg.Scenes == "" {
		cfg.Scenes = cfg.ProjectSettings.Values.GameScene
		if cfg.Scenes == "" {
			return fmt.Errorf("no game scene in project, specify -scene")
		}
	}
	targetOS, arch, _ := strings.Cut(build.target, "-")
	if targetOS == "" || arch == "" {
		return fmt.Errorf("expected -target OS-architecture, got %q", build.target)
	}
	target := authoring.Target(targetOS)
	if *out != "" {
		data, err := target.Compile(cfg.Project, cfg.Scenes, cfg.Profile)
		if err != nil {
			return err
		}
		return build.export(context.Background(), *out, data)
	}

	cfg.Preview = filepath.Join(build.source, "studio", "preview")
	cfg.PreviewWatch = build.source
	cfg.Plugins = []core.Plugin{authoring.Plugin{}}
	cfg.GameSnapshot = target.Snapshot
	cfg.GameExport = build.exportTo(cfg.Project)
	if path, err := studio.SettingsPath(); err == nil {
		prefs, err := studio.ReadSettings(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Studio settings:", err)
		}
		cfg.Settings, cfg.UserSettingsDir = &prefs, filepath.Dir(path)
	}
	return studio.Run(context.Background(), cfg)
}

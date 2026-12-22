package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type playerBuild struct {
	source, packager, target string
}

func (b playerBuild) exportTo(project string) func(context.Context, []byte) (string, error) {
	return func(ctx context.Context, data []byte) (string, error) {
		dir := filepath.Join(project, "builds")
		if err := os.MkdirAll(dir, 0755); err != nil {
			return "", err
		}
		out := filepath.Join(dir, "Harbor-"+time.Now().Format("20060102-150405")+".zip")
		return out, b.export(ctx, out, data)
	}
}

func (b playerBuild) export(ctx context.Context, out string, data []byte) error {
	if filepath.Ext(out) == ".json" {
		f, err := os.OpenFile(out, os.O_EXCL|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		if _, err = f.Write(data); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}
	if filepath.Ext(out) != ".zip" {
		return fmt.Errorf("choose a .zip package or .json stage")
	}
	if b.packager == "" {
		root, err := moduleDir("github.com/trogonengine/trogon")
		if err != nil {
			return fmt.Errorf("specify -packager for ZIP export: %w", err)
		}
		b.packager = filepath.Join(root, "packaging", "desktop.py")
	}
	dir, err := os.MkdirTemp("", "harbor-export-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err = os.WriteFile(filepath.Join(dir, "harbor.stage.json"), data, 0600); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "python3", "-B", b.packager, "build", b.source, out, "--name", "Harbor", "--target", b.target, "--assets", dir)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

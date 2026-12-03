package springboot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVueCopyFrontendReplacesAppTitleWithArtifactID(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "generated-app")
	pc := ProjectConfig{
		AppName:    projectDir,
		ArtifactID: "orders-service",
		Frontend:   FrontendVue,
	}

	vueConfig := NewVueConfig(projectGenerator{tmplFS: tmplsFS})
	if err := vueConfig.copyFrontend(pc); err != nil {
		t.Fatalf("copyFrontend() error = %v", err)
	}

	for _, file := range vueFrontend.titleFiles {
		filePath := filepath.Join(projectDir, "frontend", file)
		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("ReadFile(%q) error = %v", filePath, err)
		}
		if strings.Contains(string(content), vueAppTitle) {
			t.Errorf("generated file %q still contains the default title", filePath)
		}
		if !strings.Contains(string(content), pc.ArtifactID) {
			t.Errorf("generated file %q does not contain ArtifactID %q", filePath, pc.ArtifactID)
		}
	}

	navbarPath := filepath.Join(projectDir, "frontend", "src", "components", "Navbar.vue")
	navbar, err := os.ReadFile(navbarPath)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", navbarPath, err)
	}
	if !strings.Contains(string(navbar), "{{ user?.name }}") {
		t.Error("Vue template expressions were unexpectedly processed")
	}

	for _, file := range []string{"package.json", "vite.config.ts", ".gitignore", "public/favicon.ico", "src/main.ts", "src/App.vue"} {
		if _, err := os.Stat(filepath.Join(projectDir, "frontend", file)); err != nil {
			t.Errorf("expected generated file %q: %v", file, err)
		}
	}
}

func TestVueGenerateCreatesSpaForwardController(t *testing.T) {
	// executeTemplate resolves the project directory relative to the working directory.
	t.Chdir(t.TempDir())
	projectDir := "generated-app"
	pc := ProjectConfig{
		AppName:     projectDir,
		ArtifactID:  "orders-service",
		BasePackage: "com.example.orders",
		Frontend:    FrontendVue,
	}

	if err := NewVueConfig(projectGenerator{tmplFS: tmplsFS}).generate(pc); err != nil {
		t.Fatalf("generate() error = %v", err)
	}

	controllerPath := filepath.Join(projectDir, "src", "main", "java", "com", "example", "orders", "ui", "SpaForwardController.java")
	content, err := os.ReadFile(controllerPath)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", controllerPath, err)
	}
	if !strings.Contains(string(content), "package com.example.orders.ui;") {
		t.Error("SpaForwardController has unexpected package declaration")
	}
}

func TestVueGenerateSkipsWhenNotSelected(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "generated-app")
	pc := ProjectConfig{AppName: projectDir, Frontend: FrontendAngular}

	if err := NewVueConfig(projectGenerator{tmplFS: tmplsFS}).generate(pc); err != nil {
		t.Fatalf("generate() error = %v", err)
	}
	if _, err := os.Stat(projectDir); !os.IsNotExist(err) {
		t.Errorf("expected no output for non-Vue frontend, stat err = %v", err)
	}
}

func TestVueFrontendFlags(t *testing.T) {
	if !FrontendVue.IsValid() {
		t.Error("FrontendVue should be valid")
	}
	pc := ProjectConfig{Frontend: FrontendVue}
	if !pc.VueSupport() || !pc.SPASupport() || !pc.RestApiEnabled() || pc.ReactSupport() || pc.AngularSupport() {
		t.Errorf("unexpected Vue frontend flags: %+v", pc)
	}
	if got := pc.FrontendDistDir(); got != "dist" {
		t.Errorf("FrontendDistDir() = %q, want %q", got, "dist")
	}
}

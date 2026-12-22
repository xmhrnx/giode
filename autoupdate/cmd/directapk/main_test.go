package main

import (
	"os"
	"strings"
	"testing"
)

func TestDirectOnly(t *testing.T) {
	t.Chdir(t.TempDir())
	original := "[app]\nname = \"test\"\n[android]\npermissions = [\n \"network\",\n]\njava = [\"old\"]\n[ios]\n"
	if err := os.WriteFile("giode.toml", []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if err := build([]string{"sh", "-c", "grep -q REQUEST_INSTALL_PACKAGES giode.toml && grep -q DirectAPK.java giode.toml && grep -q old giode.toml"}); err != nil {
		t.Fatal(err)
	}
	if err := build([]string{"false"}); err == nil {
		t.Fatal("failure ignored")
	}
	if err := build([]string{"true", "aab"}); err == nil {
		t.Fatal("accepted store bundle")
	}
	if b, _ := os.ReadFile("giode.toml"); string(b) != original {
		t.Fatal("configuration changed")
	}
	cfg, _ := configure("[android]\n[ios]\n", "test.java")
	if !strings.Contains(cfg, "REQUEST_INSTALL_PACKAGES") {
		t.Fatal("permission missing")
	}
}

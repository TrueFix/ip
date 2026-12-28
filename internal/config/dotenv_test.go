package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := LoadDotEnv(path); err != nil {
		t.Fatal("missing file rejected", err)
	}
	want := map[string]string{
		"DOTENV_PLAIN": "abc=#1", "DOTENV_COMMENT": "24h", "DOTENV_DOUBLE": "a # b",
		"DOTENV_SINGLE": "$HOME", "DOTENV_EXPORT": "yes", "DOTENV_EMPTY": "", "DOTENV_SET": "shell",
	}
	for name := range want {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	t.Setenv("DOTENV_SET", "shell")
	content := "# comment\r\n\r\nDOTENV_PLAIN=abc=#1\r\nDOTENV_COMMENT=24h # daily\nDOTENV_DOUBLE=\"a # b\" # c\n" +
		"DOTENV_SINGLE='$HOME'\nexport DOTENV_EXPORT=yes\nDOTENV_EMPTY=\nDOTENV_SET=file\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := LoadDotEnv(path); err != nil {
		t.Fatal(err)
	}
	for name, value := range want {
		if got := os.Getenv(name); got != value {
			t.Errorf("%s: got %q, want %q", name, got, value)
		}
	}
	for _, bad := range []string{"private-value", "BAD NAME=private-value", "DOTENV_BAD=\"private-value"} {
		if err := os.WriteFile(path, []byte("# first\n"+bad), 0600); err != nil {
			t.Fatal(err)
		}
		err := LoadDotEnv(path)
		if err == nil || !strings.Contains(err.Error(), "line 2") || strings.Contains(err.Error(), "private-value") {
			t.Errorf("%q: unhelpful or unsafe error: %v", bad, err)
		}
	}
}

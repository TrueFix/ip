package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// LoadDotEnv sets variables from a .env file, if there is one. Variables already
// in the environment win. Values are literal: nothing is expanded. Errors give
// line numbers only and never include file contents.
func LoadDotEnv(path string) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return errors.New("cannot read " + path)
	}
	for i, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		name, value, ok := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		name = strings.TrimSpace(name)
		if ok = ok && envName.MatchString(name); ok {
			value, ok = dotEnvValue(strings.TrimSpace(value))
		}
		if !ok {
			return fmt.Errorf("%s line %d is not a valid NAME=value setting", path, i+1)
		}
		if _, set := os.LookupEnv(name); set {
			continue
		}
		if err := os.Setenv(name, value); err != nil {
			return fmt.Errorf("%s line %d is not a valid NAME=value setting", path, i+1)
		}
	}
	return nil
}

// dotEnvValue removes surrounding quotes and trailing " # comments".
func dotEnvValue(v string) (string, bool) {
	if v != "" && (v[0] == '"' || v[0] == '\'') {
		value, rest, closed := strings.Cut(v[1:], v[:1])
		rest = strings.TrimSpace(rest)
		return value, closed && (rest == "" || rest[0] == '#')
	}
	if strings.HasPrefix(v, "#") {
		return "", true
	}
	for _, comment := range []string{" #", "\t#"} {
		v, _, _ = strings.Cut(v, comment)
	}
	return strings.TrimSpace(v), true
}

package config

import (
	"bufio"
	"os"
	"strings"
)

// DotenvPathFor returns the environment file to load for a given APP_ENV value.
// Only "local" (or unset) uses the dev file; every other environment
// (staging, production) uses the prod file. Paths are relative to the process
// working directory, which is the repository root when running the api.
func DotenvPathFor(appEnv string) string {
	if appEnv == "" || appEnv == "local" {
		return "internal/config/dev/.env"
	}
	return "internal/config/prod/.env"
}

// LoadDotenv reads a dotenv-style file and sets any variables it defines into
// the process environment. Values already present in the environment are left
// untouched, so the real environment (shell, container, CI) always wins over
// the file — the file only fills in what is missing (12-factor style).
//
// A missing file is not an error: production supplies configuration through the
// environment directly and ships no .env. Only genuine read failures propagate.
func LoadDotenv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Support an optional "export KEY=VALUE" form.
		line = strings.TrimPrefix(line, "export ")

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue // not a KEY=VALUE line; skip silently
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}

		value = strings.TrimSpace(value)
		value = unquote(value)

		if _, exists := os.LookupEnv(key); exists {
			continue // real environment takes precedence
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// unquote strips a single matching pair of surrounding single or double quotes.
func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port string
	StorageDir string
	IsTempDir bool
}

func Load(envFile string) (Config, error) {
	if f, err := os.Open(envFile); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if ok && os.Getenv(strings.TrimSpace(key)) == "" {
				os.Setenv(strings.TrimSpace(key), strings.Trim(strings.TrimSpace(val), `"'`))
			}
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	storageDir := os.Getenv("STORAGE_DIR")
	isTemp := false
	if storageDir == "" {
		tmp, err := os.MkdirTemp("", "cloud-drive-*")
		if err != nil {
			return Config{}, err
		}
		storageDir = tmp
		isTemp = true
	}

	return Config{
		Port: port,
		StorageDir: storageDir,
		IsTempDir: isTemp,
	}, nil
}
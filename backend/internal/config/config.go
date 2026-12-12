package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type StorageDir struct {
	Dir       string
	IsTempDir bool
}

type Config struct {
	Port           string
	DBPath         string
	DriveStorage   StorageDir
	GalleryStorage StorageDir
	MusicStorage   StorageDir
	JWTSecret      string
	JWTTTL         time.Duration
	AuthPass       string
}

func LoadStorage(envKey string) (StorageDir, error) {
	dir := os.Getenv(envKey)
	if dir != "" {
		return StorageDir{Dir: dir, IsTempDir: false}, nil
	}

	tmp, err := os.MkdirTemp("", "cloud-drive-*")
	if err != nil {
		return StorageDir{}, err
	}

	return StorageDir{Dir: tmp, IsTempDir: true}, nil
}

func parseEnvValue(raw string) string {
	val := strings.TrimSpace(raw)
	if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
		return val[1 : len(val)-1]
	}
	if idx := strings.Index(val, "#"); idx != -1 {
		val = strings.TrimSpace(val[:idx])
	}
	return val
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
				os.Setenv(strings.TrimSpace(key), parseEnvValue(val))
			}
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./cloud-drive.db"
	}

	jwtSecret := os.Getenv("JWTSecret")
	if jwtSecret == "" {
		return Config{}, errors.New("JWTSecret is required")
	}

	jwtTTL := 24 * time.Hour
	if rawTTL := os.Getenv("JWTTTL"); rawTTL != "" {
		hours, err := strconv.Atoi(rawTTL)
		if err != nil || hours <= 0 {
			return Config{}, fmt.Errorf("invalid JWTTTL %q: must be a positive integer (hours)", rawTTL)
		}
		jwtTTL = time.Duration(hours) * time.Hour
	}

	driveStorage, err := LoadStorage("DRIVE_DIR")
	if err != nil {
		return Config{}, err
	}

	galleryStorage, err := LoadStorage("GALLERY_DIR")
	if err != nil {
		if driveStorage.IsTempDir {
			os.RemoveAll(driveStorage.Dir)
		}
		return Config{}, err
	}

	musicStorage, err := LoadStorage("MUSIC_DIR")
	if err != nil {
		if driveStorage.IsTempDir {
			os.RemoveAll(driveStorage.Dir)
		}
		if galleryStorage.IsTempDir {
			os.RemoveAll(galleryStorage.Dir)
		}
		return Config{}, err
	}

	return Config{
		Port:           port,
		DBPath:         dbPath,
		DriveStorage:   driveStorage,
		GalleryStorage: galleryStorage,
		MusicStorage:   musicStorage,
		JWTSecret:      jwtSecret,
		JWTTTL:         jwtTTL,
		AuthPass:       os.Getenv("AUTH_PASS"),
	}, nil
}

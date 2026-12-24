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

type R2Config struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	BucketName      string
	PublicBaseURL   string
}

func (r R2Config) IsConfigured() bool {
	return r.AccountID != "" && r.AccessKeyID != "" && r.SecretAccessKey != "" && r.BucketName != ""
}

type Config struct {
	Port         string
	DBPath       string
	DriveStorage StorageDir
	MusicStorage StorageDir
	R2           R2Config
	JWTSecret      string
	JWTTTL         time.Duration
	AuthPass       string
	PipelineAPIKey string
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

	musicStorage, err := LoadStorage("MUSIC_DIR")
	if err != nil {
		if driveStorage.IsTempDir {
			os.RemoveAll(driveStorage.Dir)
		}
		return Config{}, err
	}

	r2Cfg := R2Config{
		AccountID:       os.Getenv("R2_ACCOUNT_ID"),
		AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		BucketName:      os.Getenv("R2_BUCKET_NAME"),
		PublicBaseURL:   strings.TrimRight(os.Getenv("R2_PUBLIC_BASE_URL"), "/"),
	}

	return Config{
		Port:         port,
		DBPath:       dbPath,
		DriveStorage: driveStorage,
		MusicStorage: musicStorage,
		R2:           r2Cfg,
		JWTSecret:      jwtSecret,
		JWTTTL:         jwtTTL,
		AuthPass:       os.Getenv("AUTH_PASS"),
		PipelineAPIKey: os.Getenv("PIPELINE_API_KEY"),
	}, nil
}

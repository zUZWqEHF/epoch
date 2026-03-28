package s3

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ConfigFromEnv creates an S3 Config from environment variables.
// Falls back to reading ~/.ofs/s3.env if env vars are not set.
func ConfigFromEnv(prefix string) (*Config, error) {
	ak := os.Getenv("S3_ACCESS_KEY")
	sk := os.Getenv("S3_SECRET_KEY")
	bucket := os.Getenv("S3_BUCKET")
	endpoint := os.Getenv("S3_ENDPOINT")
	region := os.Getenv("S3_REGION")

	// Fallback: load from ~/.ofs/s3.env
	if ak == "" || bucket == "" {
		if err := loadEnvFile(); err == nil {
			if ak == "" {
				ak = os.Getenv("S3_ACCESS_KEY")
			}
			if sk == "" {
				sk = os.Getenv("S3_SECRET_KEY")
			}
			if bucket == "" {
				bucket = os.Getenv("S3_BUCKET")
			}
			if endpoint == "" {
				endpoint = os.Getenv("S3_ENDPOINT")
			}
			if region == "" {
				region = os.Getenv("S3_REGION")
			}
		}
	}

	if ak == "" || bucket == "" {
		return nil, fmt.Errorf("S3_ACCESS_KEY and S3_BUCKET are required (set env or ~/.ofs/s3.env)")
	}

	useSSL := true
	if endpoint != "" && strings.HasPrefix(endpoint, "http://") {
		useSSL = false
	}

	return &Config{
		Endpoint:  endpoint,
		AccessKey: ak,
		SecretKey: sk,
		Bucket:    bucket,
		Prefix:    prefix,
		Region:    region,
		UseSSL:    useSSL,
	}, nil
}

// ConfigFromConfigMap reads S3 credentials from a Kubernetes ConfigMap.
func ConfigFromConfigMap(namespace, name, prefix string) (*Config, error) {
	out, err := exec.Command("kubectl", "get", "configmap", name, "-n", namespace, "-o", "json").Output()
	if err != nil {
		return nil, fmt.Errorf("kubectl get configmap %s -n %s: %w", name, namespace, err)
	}

	var cm struct {
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal(out, &cm); err != nil {
		return nil, fmt.Errorf("parse configmap: %w", err)
	}

	ak := cm.Data["S3_ACCESS_KEY"]
	sk := cm.Data["S3_SECRET_KEY"]
	bucket := cm.Data["S3_BUCKET"]
	endpoint := cm.Data["S3_ENDPOINT"]
	region := cm.Data["S3_REGION"]

	if ak == "" || bucket == "" {
		return nil, fmt.Errorf("configmap %s/%s missing S3_ACCESS_KEY or S3_BUCKET", namespace, name)
	}

	useSSL := true
	if endpoint != "" && strings.HasPrefix(endpoint, "http://") {
		useSSL = false
	}

	return &Config{
		Endpoint:  endpoint,
		AccessKey: ak,
		SecretKey: sk,
		Bucket:    bucket,
		Prefix:    prefix,
		Region:    region,
		UseSSL:    useSSL,
	}, nil
}

func loadEnvFile() error {
	home, _ := os.UserHomeDir()
	data, err := os.ReadFile(home + "/.ofs/s3.env")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		os.Setenv(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	return nil
}

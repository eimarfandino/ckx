package cmd

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAWSConfig_RegionFallback(t *testing.T) {
	const cfgFile = `[profile with-region]
region = eu-west-1
sso_region = eu-central-1
sso_start_url = https://example.awsapps.com/start
sso_account_id = 111111111111
sso_role_name = Operator

[profile sso-only]
sso_region = eu-central-1
sso_start_url = https://example.awsapps.com/start
sso_account_id = 111111111111
sso_role_name = Operator

[profile nothing]
output = json
`
	tests := []struct {
		name         string
		profile      string
		env          map[string]string
		wantRegion   string
		wantFallback bool
	}{
		{"explicit region wins", "with-region", nil, "eu-west-1", false},
		{"falls back to sso_region", "sso-only", nil, "eu-central-1", true},
		{"AWS_REGION beats sso_region", "sso-only", map[string]string{"AWS_REGION": "us-east-1"}, "us-east-1", false},
		{"no region anywhere", "nothing", nil, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			if err := os.WriteFile(path, []byte(cfgFile), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("AWS_CONFIG_FILE", path)
			t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(t.TempDir(), "credentials"))
			t.Setenv("AWS_REGION", "")
			t.Setenv("AWS_DEFAULT_REGION", "")
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			cfg, fellBack, err := loadAWSConfig(context.Background(), tt.profile)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Region != tt.wantRegion || fellBack != tt.wantFallback {
				t.Errorf("got region %q fallback %v, want %q %v", cfg.Region, fellBack, tt.wantRegion, tt.wantFallback)
			}
		})
	}
}

package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalOnlyConfiguration(t *testing.T) {
	workdir := t.TempDir()
	if err := os.Mkdir(filepath.Join(workdir, "public"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(workdir, "storage"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EBK_WORK_DIR", workdir)
	t.Setenv("EBK_STORAGE_LOCAL_FILESYSTEM_PATH", filepath.Join(workdir, "storage"))
	config, err := LoadConfiguration("../../conf/ezbookkeeping.ini")
	if err != nil || !config.LocalOnly {
		t.Fatalf("local configuration failed: %v", err)
	}
	for _, tc := range []struct{ key, value string }{
		{"EBK_SERVER_HTTP_ADDR", "0.0.0.0"},
		{"EBK_SERVER_ROOT_URL", "https://remote.invalid/"},
		{"EBK_STORAGE_TYPE", "s3"},
		{"EBK_DATABASE_TYPE", "mysql"},
		{"EBK_MAIL_ENABLE_SMTP", "true"},
		{"EBK_AUTH_ENABLE_OAUTH2_AUTH", "true"},
		{"EBK_MCP_ENABLE_MCP", "true"},
		{"EBK_SECURITY_ENABLE_API_TOKEN", "true"},
		{"EBK_AI_TRANSACTION_FROM_AI_TEXT_RECOGNITION", "true"},
		{"EBK_AI_TRANSACTION_FROM_AI_IMAGE_RECOGNITION", "true"},
		{"EBK_AI_INSIGHTS_EXPLORER_CODING_ASSISTANT", "true"},
		{"EBK_LLM_TEXT_RECOGNITION_LLM_PROVIDER", "openai"},
		{"EBK_MAP_MAP_PROVIDER", "openstreetmap"},
		{"EBK_EXCHANGE_RATES_DATA_SOURCE", "euro_central_bank"},
		{"EBK_USER_AVATAR_PROVIDER", "gravatar"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, err := LoadConfiguration("../../conf/ezbookkeeping.ini"); err == nil {
				t.Fatalf("unsafe environment override accepted: %s", tc.key)
			}
		})
	}
}

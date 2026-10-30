package settings

import (
	"fmt"
	"net"
	"net/url"

	"github.com/mayswind/ezbookkeeping/pkg/core"
)

// Validate after all INI and environment overrides, before initializing services.
func validateLocalOnlyConfiguration(config *Config) error {
	if !config.LocalOnly {
		return nil
	}

	ip := net.ParseIP(config.HttpAddr)
	root, err := url.Parse(config.RootUrl)
	if config.Protocol != SCHEME_HTTP || ip == nil || !ip.IsLoopback() ||
		err != nil || root.Scheme != "http" || !isLoopbackHostname(root.Hostname()) {
		return fmt.Errorf("local_only requires an HTTP listener and root_url on loopback")
	}
	if config.DatabaseConfig == nil || config.DatabaseConfig.DatabaseType != Sqlite3DbType ||
		config.StorageType != LocalFileSystemObjectStorageType {
		return fmt.Errorf("local_only requires SQLite and local_filesystem storage")
	}
	if config.EnableSMTP || config.EnableOAuth2Login || config.EnableMCPServer || config.EnableAPIToken ||
		config.TransactionFromAITextRecognition || config.TransactionFromAIImageRecognition || config.InsightsExplorerCodingAssistant ||
		config.MapProvider != "" || config.ExchangeRatesDataSource != UserCustomExchangeRatesDataSource ||
		(config.AvatarProvider != "" && config.AvatarProvider != core.USER_AVATAR_PROVIDER_INTERNAL) {
		return fmt.Errorf("local_only forbids SMTP, OAuth, MCP, API tokens, AI, maps, remote avatars and online exchange rates")
	}
	for _, llm := range []*LLMConfig{config.TextRecognitionLLMConfig, config.ReceiptImageRecognitionLLMConfig, config.CodingAssistantLLMConfig} {
		if llm != nil && llm.LLMProvider != "" {
			return fmt.Errorf("local_only requires all LLM providers to be disabled")
		}
	}
	return nil
}

func isLoopbackHostname(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

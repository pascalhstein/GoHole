package config

import (
	"encoding/json"
	"os"
	"time"
)

type Config struct {
    DNS struct {
        UpstreamServers       []string `json:"upstream_servers"`
        ListenAddr     string `json:"listen_addr"`
		TLSListenAddr     string `json:"tls_listen_addr"`
		TLSPemFile     string `json:"tls_cert_pem_file"`
		TLSKeyFile     string `json:"tls_cert_key_file"`
        CacheTTLSeconds int   `json:"cache_ttl_seconds"`
    } `json:"dns"`
    Web struct {
        ListenAddr string `json:"listen_addr"`
		PemFile string `json:"cert_pem_file"`
		KeyFile string `json:"cert_key_file"`
    } `json:"web"`
	Database struct {
        File string `json:"file"`
    } `json:"database"`
	DefaultBlocklistSources []string `json:"default_blocklist_sources"`
	BlocklistWorkerInterval int `json:"blocklist_worker_interval"`
}

func LoadConfig(path string) (*Config, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()

    cfg := &Config{}
    decoder := json.NewDecoder(f)
    if err := decoder.Decode(cfg); err != nil {
        return nil, err
    }

    return cfg, nil
}

func (c *Config) DNSTTL() time.Duration {
    return time.Duration(c.DNS.CacheTTLSeconds) * time.Second
}

func (c *Config) WriteConfiguration(configElements *Config) error {
	data, err := json.MarshalIndent(configElements, "", "    ")
    if err != nil {
        return err
    }
	if err := os.WriteFile("settings.json", data, 0644); err != nil {
        return err
    }
	return nil
}

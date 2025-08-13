package search

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	"golang-ecomm/internal/config"
	"golang-ecomm/internal/utils"

	"github.com/elastic/go-elasticsearch/v8"
	"go.uber.org/zap"
)

type ElasticsearchClient struct {
	client *elasticsearch.Client
	config *config.Config
}

type ElasticsearchConfig struct {
	URLs      []string `mapstructure:"urls"`
	Username  string   `mapstructure:"username"`
	Password  string   `mapstructure:"password"`
	CloudID   string   `mapstructure:"cloud_id"`
	APIKey    string   `mapstructure:"api_key"`
	CertFile  string   `mapstructure:"cert_file"`
	KeyFile   string   `mapstructure:"key_file"`
	CAFile    string   `mapstructure:"ca_file"`
	VerifySSL bool     `mapstructure:"verify_ssl"`
	Timeout   int      `mapstructure:"timeout"`
}

func NewElasticsearchClient(cfg *config.Config) (*ElasticsearchClient, error) {
	// Default configuration for development
	esConfig := elasticsearch.Config{
		Addresses: []string{
			"http://localhost:9200",
		},
		Transport: &http.Transport{
			MaxIdleConnsPerHost:   10,
			ResponseHeaderTimeout: 10 * time.Second,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	// Override with configuration if available
	if cfg.Elasticsearch != nil {
		if len(cfg.Elasticsearch.URLs) > 0 {
			esConfig.Addresses = cfg.Elasticsearch.URLs
		}
		
		if cfg.Elasticsearch.Username != "" && cfg.Elasticsearch.Password != "" {
			esConfig.Username = cfg.Elasticsearch.Username
			esConfig.Password = cfg.Elasticsearch.Password
		}
		
		if cfg.Elasticsearch.CloudID != "" {
			esConfig.CloudID = cfg.Elasticsearch.CloudID
		}
		
		if cfg.Elasticsearch.APIKey != "" {
			esConfig.APIKey = cfg.Elasticsearch.APIKey
		}

		if cfg.Elasticsearch.Timeout > 0 {
			timeout := time.Duration(cfg.Elasticsearch.Timeout) * time.Second
			esConfig.Transport = &http.Transport{
				MaxIdleConnsPerHost:   10,
				ResponseHeaderTimeout: timeout,
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: !cfg.Elasticsearch.VerifySSL,
				},
			}
		}
	}

	client, err := elasticsearch.NewClient(esConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Elasticsearch client: %w", err)
	}

	esClient := &ElasticsearchClient{
		client: client,
		config: cfg,
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := esClient.ping(ctx); err != nil {
		utils.Warn("Elasticsearch connection failed, search features will be limited", zap.Error(err))
		// Don't fail completely, just log warning
		return esClient, nil
	}

	utils.Info("Successfully connected to Elasticsearch")
	return esClient, nil
}

func (es *ElasticsearchClient) ping(ctx context.Context) error {
	res, err := es.client.Ping(es.client.Ping.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to ping Elasticsearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("Elasticsearch ping failed: %s", res.Status())
	}

	return nil
}

func (es *ElasticsearchClient) GetClient() *elasticsearch.Client {
	return es.client
}

func (es *ElasticsearchClient) IsHealthy(ctx context.Context) bool {
	return es.ping(ctx) == nil
}

func (es *ElasticsearchClient) Close() error {
	// Elasticsearch client doesn't have explicit close method
	// Connection pool is managed automatically
	return nil
}
package provider

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"time"

	"code.gitea.io/sdk/gitea"
)

// Config is per-provider, specifies where to connect to gitea.
type Config struct {
	Token      string
	Username   string
	Password   string
	BaseURL    string
	Insecure   bool
	CACertFile string
}

// Client returns a *gitea.Client to interact with the configured gitea instance.
func (c *Config) Client() (*gitea.Client, error) {
	if c.Token == "" && c.Username == "" {
		return nil, fmt.Errorf("either a token or a username needs to be used")
	}

	// Configure TLS/SSL.
	tlsConfig := tls.Config{}

	// If a CACertFile has been specified, use that for cert validation.
	if c.CACertFile != "" {
		caCert, err := os.ReadFile(c.CACertFile)
		if err != nil {
			return nil, err
		}

		caCertPool := x509.NewCertPool()
		caCertPool.AppendCertsFromPEM(caCert)
		tlsConfig.RootCAs = caCertPool
	}

	// If configured as insecure, turn off SSL verification.
	//nolint:gosec
	tlsConfig.InsecureSkipVerify = c.Insecure

	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("unexpected http.DefaultTransport type: %T", http.DefaultTransport)
	}

	transport := defaultTransport.Clone()
	transport.TLSClientConfig = &tlsConfig
	transport.MaxIdleConnsPerHost = 100
	transport.TLSHandshakeTimeout = 10 * time.Second

	httpClient := &http.Client{
		Transport: transport,
	}

	if c.BaseURL == "" {
		c.BaseURL = "https://gitea.com"
	}

	var (
		client *gitea.Client
		err    error
	)

	if c.Token != "" {
		client, err = gitea.NewClient(c.BaseURL, gitea.SetToken(c.Token), gitea.SetHTTPClient(httpClient))
		if err != nil {
			return nil, err
		}
	}

	if c.Username != "" {
		client, err = gitea.NewClient(c.BaseURL, gitea.SetBasicAuth(c.Username, c.Password), gitea.SetHTTPClient(httpClient))
		if err != nil {
			return nil, err
		}
	}

	// Test the credentials by checking we can get information about the authenticated user.
	_, _, err = client.GetMyUserInfo()

	return client, err
}

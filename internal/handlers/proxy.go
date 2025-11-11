package handlers

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ServiceProxy handles proxying requests to backend services
type ServiceProxy struct {
	serviceURL string
	client     *http.Client
	logger     *zap.SugaredLogger
}

// NewServiceProxy creates a new service proxy
func NewServiceProxy(serviceURL string, logger *zap.SugaredLogger) *ServiceProxy {
	return &ServiceProxy{
		serviceURL: serviceURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		logger: logger,
	}
}

// Proxy forwards the request to the backend service
func (p *ServiceProxy) Proxy(c *gin.Context) {
	// Build target URL
	targetURL := p.serviceURL + c.Request.URL.Path
	if c.Request.URL.RawQuery != "" {
		targetURL += "?" + c.Request.URL.RawQuery
	}

	// Read request body
	var bodyBytes []byte
	if c.Request.Body != nil {
		bodyBytes, _ = io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}

	// Create proxy request
	proxyReq, err := http.NewRequest(c.Request.Method, targetURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		p.logger.Errorf("Failed to create proxy request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create proxy request"})
		return
	}

	// Copy headers (excluding some hop-by-hop headers)
	for key, values := range c.Request.Header {
		if key == "Connection" || key == "Keep-Alive" || key == "Proxy-Authenticate" ||
			key == "Proxy-Authorization" || key == "TE" || key == "Trailers" ||
			key == "Transfer-Encoding" || key == "Upgrade" {
			continue
		}
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// Add request ID if available
	if requestID, exists := c.Get("requestID"); exists {
		proxyReq.Header.Set("X-Request-ID", requestID.(string))
	}

	// Execute request
	start := time.Now()
	resp, err := p.client.Do(proxyReq)
	duration := time.Since(start)

	if err != nil {
		p.logger.Errorf("Proxy request failed: %v (took %v)", err, duration)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Service unavailable"})
		return
	}
	defer resp.Body.Close()

	// Log request
	p.logger.Debugf("Proxied %s %s -> %s (status: %d, duration: %v)",
		c.Request.Method, c.Request.URL.Path, targetURL, resp.StatusCode, duration)

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Writer.Header().Add(key, value)
		}
	}

	// Copy response body
	c.Writer.WriteHeader(resp.StatusCode)
	io.Copy(c.Writer, resp.Body)
}

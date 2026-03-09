package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGatewayService_BuildUpstreamRequest_AnthropicOAuthViaVercel(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	c.Request.Header.Set("User-Agent", "claude-cli/1.0.0")

	ctx := WithAnthropicOAuthVercelRoute(context.Background(), &AnthropicOAuthVercelRoute{
		Enabled:      true,
		APIKey:       "vercel-group-key",
		APIKeySource: "group",
	})
	account := &Account{
		ID:          301,
		Name:        "anthropic-oauth-vercel",
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Concurrency: 1,
		Status:      StatusActive,
		Schedulable: true,
	}
	svc := &GatewayService{}

	req, err := svc.buildUpstreamRequest(
		ctx,
		c,
		account,
		[]byte(`{"model":"claude-3-7-sonnet-20250219","stream":true}`),
		"oauth-access-token",
		"oauth",
		"claude-3-7-sonnet-20250219",
		true,
		false,
	)
	require.NoError(t, err)
	require.Equal(t, claudeVercelMessagesURL, req.URL.String())
	require.Equal(t, "Bearer oauth-access-token", req.Header.Get("authorization"))
	require.Equal(t, "Bearer vercel-group-key", req.Header.Get(vercelAIGatewayAPIKeyHeader))
	require.Equal(t, "2023-06-01", req.Header.Get("anthropic-version"))
}

func TestGatewayService_BuildCountTokensRequest_AnthropicOAuthViaVercel(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages/count_tokens", nil)

	ctx := WithAnthropicOAuthVercelRoute(context.Background(), &AnthropicOAuthVercelRoute{
		Enabled:      true,
		APIKey:       "vercel-global-key",
		APIKeySource: "global",
	})
	account := &Account{
		ID:          302,
		Name:        "anthropic-oauth-count-tokens",
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Concurrency: 1,
		Status:      StatusActive,
		Schedulable: true,
	}
	svc := &GatewayService{}

	req, err := svc.buildCountTokensRequest(
		ctx,
		c,
		account,
		[]byte(`{"model":"claude-3-7-sonnet-20250219"}`),
		"oauth-access-token",
		"oauth",
		"claude-3-7-sonnet-20250219",
		false,
	)
	require.NoError(t, err)
	require.Equal(t, claudeVercelCountTokensURL, req.URL.String())
	require.Equal(t, "Bearer oauth-access-token", req.Header.Get("authorization"))
	require.Equal(t, "Bearer vercel-global-key", req.Header.Get(vercelAIGatewayAPIKeyHeader))
}

func TestGatewayService_BuildUpstreamRequest_AnthropicOAuthWithoutVercelKeepsDirectURL(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)

	account := &Account{
		ID:          303,
		Name:        "anthropic-oauth-direct",
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Concurrency: 1,
		Status:      StatusActive,
		Schedulable: true,
	}
	svc := &GatewayService{}

	req, err := svc.buildUpstreamRequest(
		context.Background(),
		c,
		account,
		[]byte(`{"model":"claude-3-7-sonnet-20250219"}`),
		"oauth-access-token",
		"oauth",
		"claude-3-7-sonnet-20250219",
		false,
		false,
	)
	require.NoError(t, err)
	require.Equal(t, claudeAPIURL, req.URL.String())
	require.Empty(t, req.Header.Get(vercelAIGatewayAPIKeyHeader))
}

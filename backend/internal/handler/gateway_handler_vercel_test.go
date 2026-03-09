package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type vercelGatewaySettingRepoStub struct {
	values map[string]string
}

func (s *vercelGatewaySettingRepoStub) Get(_ context.Context, key string) (*service.Setting, error) {
	value, ok := s.values[key]
	if !ok {
		return nil, service.ErrSettingNotFound
	}
	return &service.Setting{Key: key, Value: value}, nil
}

func (s *vercelGatewaySettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	value, ok := s.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return value, nil
}

func (s *vercelGatewaySettingRepoStub) Set(_ context.Context, key, value string) error {
	if s.values == nil {
		s.values = map[string]string{}
	}
	s.values[key] = value
	return nil
}

func (s *vercelGatewaySettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := s.values[key]; ok {
			out[key] = value
		}
	}
	return out, nil
}

func (s *vercelGatewaySettingRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	if s.values == nil {
		s.values = map[string]string{}
	}
	for key, value := range settings {
		s.values[key] = value
	}
	return nil
}

func (s *vercelGatewaySettingRepoStub) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(s.values))
	for key, value := range s.values {
		out[key] = value
	}
	return out, nil
}

func (s *vercelGatewaySettingRepoStub) Delete(_ context.Context, key string) error {
	delete(s.values, key)
	return nil
}

func newGatewayHandlerTestContext() *gin.Context {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	return c
}

func newAnthropicOAuthAPIKeyForHandlerTest(enabled bool, groupKey string) *service.APIKey {
	return &service.APIKey{
		ID: 1,
		Group: &service.Group{
			ID:                              10,
			Platform:                        service.PlatformAnthropic,
			Status:                          service.StatusActive,
			Hydrated:                        true,
			AnthropicOAuthViaVercel:         enabled,
			VercelAIGatewayAPIKey:           groupKey,
			SubscriptionType:                service.SubscriptionTypeStandard,
			AllowMessagesDispatch:           false,
			ModelRoutingEnabled:             false,
			SupportedModelScopes:            []string{"claude"},
			FallbackGroupIDOnInvalidRequest: nil,
		},
	}
}

func newAnthropicOAuthAccountForHandlerTest() *service.Account {
	return &service.Account{
		ID:          11,
		Platform:    service.PlatformAnthropic,
		Type:        service.AccountTypeOAuth,
		Status:      service.StatusActive,
		Schedulable: true,
	}
}

func TestGatewayHandlerApplyAnthropicOAuthVercelRoute_GroupKey(t *testing.T) {
	c := newGatewayHandlerTestContext()
	h := &GatewayHandler{}

	err := h.applyAnthropicOAuthVercelRoute(
		c,
		newAnthropicOAuthAPIKeyForHandlerTest(true, "group-key"),
		newAnthropicOAuthAccountForHandlerTest(),
	)
	require.NoError(t, err)

	route, ok := service.AnthropicOAuthVercelRouteFromContext(c.Request.Context())
	require.True(t, ok)
	require.True(t, route.Enabled)
	require.Equal(t, "group-key", route.APIKey)
	require.Equal(t, "group", route.APIKeySource)
}

func TestGatewayHandlerApplyAnthropicOAuthVercelRoute_GlobalFallback(t *testing.T) {
	c := newGatewayHandlerTestContext()
	h := &GatewayHandler{
		settingService: service.NewSettingService(&vercelGatewaySettingRepoStub{
			values: map[string]string{
				service.SettingKeyVercelAIGatewayAPIKey: "global-key",
			},
		}, &config.Config{}),
	}

	err := h.applyAnthropicOAuthVercelRoute(
		c,
		newAnthropicOAuthAPIKeyForHandlerTest(true, ""),
		newAnthropicOAuthAccountForHandlerTest(),
	)
	require.NoError(t, err)

	route, ok := service.AnthropicOAuthVercelRouteFromContext(c.Request.Context())
	require.True(t, ok)
	require.Equal(t, "global-key", route.APIKey)
	require.Equal(t, "global", route.APIKeySource)
}

func TestGatewayHandlerApplyAnthropicOAuthVercelRoute_MissingKeyFails(t *testing.T) {
	c := newGatewayHandlerTestContext()
	h := &GatewayHandler{}

	err := h.applyAnthropicOAuthVercelRoute(
		c,
		newAnthropicOAuthAPIKeyForHandlerTest(true, ""),
		newAnthropicOAuthAccountForHandlerTest(),
	)
	require.Error(t, err)
	require.Contains(t, err.Error(), "VERCEL_AI_GATEWAY_API_KEY_NOT_CONFIGURED")
}

func TestGatewayHandlerApplyAnthropicOAuthVercelRoute_DisabledClearsContext(t *testing.T) {
	c := newGatewayHandlerTestContext()
	c.Request = c.Request.WithContext(service.WithAnthropicOAuthVercelRoute(c.Request.Context(), &service.AnthropicOAuthVercelRoute{
		Enabled:      true,
		APIKey:       "stale-key",
		APIKeySource: "group",
	}))
	h := &GatewayHandler{}

	err := h.applyAnthropicOAuthVercelRoute(
		c,
		newAnthropicOAuthAPIKeyForHandlerTest(false, ""),
		&service.Account{
			ID:          12,
			Platform:    service.PlatformAnthropic,
			Type:        service.AccountTypeAPIKey,
			Status:      service.StatusActive,
			Schedulable: true,
		},
	)
	require.NoError(t, err)

	route, ok := service.AnthropicOAuthVercelRouteFromContext(c.Request.Context())
	require.False(t, ok)
	require.Nil(t, route)
}

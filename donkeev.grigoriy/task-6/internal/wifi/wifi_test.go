package wifi

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)
	service := New(mockWiFi)
	require.Same(t, mockWiFi, service.WiFi)
}

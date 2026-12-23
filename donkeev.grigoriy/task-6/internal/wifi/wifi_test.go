package wifi

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)
	service := New(mockWiFi)

	require.Same(t, mockWiFi, service.WiFi)
}

func TestGetNames(t *testing.T) {
	tests := []struct {
		name        string
		interfaces  []*wifi.Interface
		expected    []string
		expectedErr error
	}{
		{
			name: "MultipleInterfaces",
			interfaces: []*wifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			expected: []string{"wlan0", "wlan1"},
		},
		{
			name:       "EmptyInterfaces",
			interfaces: []*wifi.Interface{},
			expected:   []string{},
		},
		{
			name:        "Error",
			expectedErr: errors.New("connection failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockWiFi := NewMockWiFiHandle(t)

			mockWiFi.EXPECT().
				Interfaces().
				Return(tt.interfaces, tt.expectedErr).
				Once()

			service := New(mockWiFi)

			result, err := service.GetNames()

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.EqualError(t, err,
					"getting interfaces: "+tt.expectedErr.Error())
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.expected, result)
		})
	}
}

func TestGetAddresses(t *testing.T) {
	mac1 := net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x01}
	mac2 := net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x02}

	tests := []struct {
		name        string
		interfaces  []*wifi.Interface
		expected    []net.HardwareAddr
		expectedErr error
	}{
		{
			name: "MultipleInterfaces",
			interfaces: []*wifi.Interface{
				{HardwareAddr: mac1},
				{HardwareAddr: mac2},
			},
			expected: []net.HardwareAddr{mac1, mac2},
		},
		{
			name:       "EmptyInterfaces",
			interfaces: []*wifi.Interface{},
			expected:   []net.HardwareAddr{},
		},
		{
			name:        "Error",
			expectedErr: errors.New("connection failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockWiFi := NewMockWiFiHandle(t)

			mockWiFi.EXPECT().
				Interfaces().
				Return(tt.interfaces, tt.expectedErr).
				Once()

			service := New(mockWiFi)

			result, err := service.GetAddresses()

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.EqualError(t, err,
					"getting interfaces: "+tt.expectedErr.Error())
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.expected, result)
		})
	}
}

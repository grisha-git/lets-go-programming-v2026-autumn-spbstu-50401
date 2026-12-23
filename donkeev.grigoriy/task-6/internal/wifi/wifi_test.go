package wifi

import (
	"errors"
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
	t.Run("SingleInterface", func(t *testing.T) {
		mockWiFi := NewMockWiFiHandle(t)

		interfaces := []*wifi.Interface{
			{Name: "wlan0"},
		}

		expected := []string{"wlan0"}

		mockWiFi.EXPECT().
			Interfaces().
			Return(interfaces, nil).
			Once()

		service := New(mockWiFi)

		result, err := service.GetNames()

		require.NoError(t, err)
		require.Equal(t, expected, result)
	})

	t.Run("MultipleInterfaces", func(t *testing.T) {
		mockWiFi := NewMockWiFiHandle(t)

		interfaces := []*wifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		}

		expected := []string{"wlan0", "wlan1"}

		mockWiFi.EXPECT().
			Interfaces().
			Return(interfaces, nil).
			Once()

		service := New(mockWiFi)

		result, err := service.GetNames()

		require.NoError(t, err)
		require.Equal(t, expected, result)
	})

	t.Run("EmptyInterfaces", func(t *testing.T) {
		mockWiFi := NewMockWiFiHandle(t)

		mockWiFi.EXPECT().
			Interfaces().
			Return([]*wifi.Interface{}, nil).
			Once()

		service := New(mockWiFi)

		result, err := service.GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{}, result)
	})

	t.Run("Error", func(t *testing.T) {
		mockWiFi := NewMockWiFiHandle(t)

		expectedErr := errors.New("connection failed")

		mockWiFi.EXPECT().
			Interfaces().
			Return(nil, expectedErr).
			Once()

		service := New(mockWiFi)

		result, err := service.GetNames()

		require.Nil(t, result)
		require.ErrorIs(t, err, expectedErr)
		require.EqualError(
			t, err, "getting interfaces: connection failed",
		)
	})
}

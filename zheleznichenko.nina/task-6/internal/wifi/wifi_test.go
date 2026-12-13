package wifi

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

func TestWiFiService_GetAddresses(t *testing.T) {
	mac1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	mac2 := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	errInterfaces := errors.New("interfaces error")

	testTable := []struct {
		name        string
		interfaces  []*wifi.Interface
		errExpected error
		expected    []net.HardwareAddr
	}{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: mac1},
				{Name: "wlan1", HardwareAddr: mac2},
			},
			errExpected: nil,
			expected:    []net.HardwareAddr{mac1, mac2},
		},
		{
			name:        "interfaces error",
			interfaces:  nil,
			errExpected: errInterfaces,
			expected:    nil,
		},
	}

	for i, row := range testTable {
		mockWiFi := NewMockWiFiHandle(t)
		mockWiFi.On("Interfaces").Return(row.interfaces, row.errExpected).Once()

		wifiService := New(mockWiFi)
		actualAddrs, err := wifiService.GetAddresses()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d, expected error: %w, actual error: %w", i, row.errExpected, err)
			require.Nil(t, actualAddrs, "row: %d, addrs must be nil", i)

			continue
		}

		require.NoError(t, err, "row: %d, error must be nil", i)
		require.Equal(t, row.expected, actualAddrs, "row: %d, expected addrs: %v, actual addrs: %v", i, row.expected, actualAddrs)
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	errInterfaces := errors.New("interfaces error")

	testTable := []struct {
		name        string
		interfaces  []*wifi.Interface
		errExpected error
		expected    []string
	}{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			errExpected: nil,
			expected:    []string{"wlan0", "wlan1"},
		},
		{
			name:        "interfaces error",
			interfaces:  nil,
			errExpected: errInterfaces,
			expected:    nil,
		},
	}

	for i, row := range testTable {
		mockWiFi := NewMockWiFiHandle(t)
		mockWiFi.On("Interfaces").Return(row.interfaces, row.errExpected).Once()

		wifiService := New(mockWiFi)
		actualNames, err := wifiService.GetNames()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d, expected error: %w, actual error: %w", i, row.errExpected, err)
			require.Nil(t, actualNames, "row: %d, names must be nil", i)

			continue
		}

		require.NoError(t, err, "row: %d, error must be nil", i)
		require.Equal(t, row.expected, actualNames, "row: %d, expected names: %v, actual names: %v", i, row.expected, actualNames)
	}
}

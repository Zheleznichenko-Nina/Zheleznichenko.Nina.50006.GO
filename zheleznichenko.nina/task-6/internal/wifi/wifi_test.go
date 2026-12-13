package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	wifiService "zheleznichenko.nina/task-6/internal/wifi"
)

var errInterfaces = errors.New("interfaces error")

func mustParseMAC(t *testing.T, addr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(addr)
	require.NoError(t, err)

	return hwAddr
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	mac1 := mustParseMAC(t, "00:11:22:33:44:55")
	mac2 := mustParseMAC(t, "66:77:88:99:aa:bb")

	tests := []struct {
		name        string
		setupMock   func(m *wifiService.MockWiFiHandle)
		expected    []net.HardwareAddr
		errExpected error
	}{
		{
			name: "success",
			setupMock: func(m *wifiService.MockWiFiHandle) {
				ifaces := []*wifi.Interface{
					{Name: "wlan0", HardwareAddr: mac1},
					{Name: "wlan1", HardwareAddr: mac2},
				}
				m.On("Interfaces").Return(ifaces, nil).Once()
			},
			expected: []net.HardwareAddr{mac1, mac2},
		},
		{
			name: "interfaces error",
			setupMock: func(m *wifiService.MockWiFiHandle) {
				m.On("Interfaces").Return(nil, errInterfaces).Once()
			},
			errExpected: errInterfaces,
		},
	}

	for i, tc := range tests {
		row := tc

		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := wifiService.NewMockWiFiHandle(t)
			row.setupMock(mockHandle)

			service := wifiService.New(mockHandle)
			actualAddrs, err := service.GetAddresses()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, actualAddrs, "row: %d, actualAddrs must be nil", i)

				return
			}

			require.NoError(t, err)
			require.Equal(
				t,
				row.expected,
				actualAddrs,
				"row: %d, expected addrs: %v, actual addrs: %v",
				i,
				row.expected,
				actualAddrs,
			)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setupMock   func(m *wifiService.MockWiFiHandle)
		expected    []string
		errExpected error
	}{
		{
			name: "success",
			setupMock: func(m *wifiService.MockWiFiHandle) {
				ifaces := []*wifi.Interface{
					{Name: "wlan0"},
					{Name: "wlan1"},
				}
				m.On("Interfaces").Return(ifaces, nil).Once()
			},
			expected: []string{"wlan0", "wlan1"},
		},
		{
			name: "interfaces error",
			setupMock: func(m *wifiService.MockWiFiHandle) {
				m.On("Interfaces").Return(nil, errInterfaces).Once()
			},
			errExpected: errInterfaces,
		},
	}

	for i, tc := range tests {
		row := tc

		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := wifiService.NewMockWiFiHandle(t)
			row.setupMock(mockHandle)

			service := wifiService.New(mockHandle)
			actualNames, err := service.GetNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, actualNames, "row: %d, actualNames must be nil", i)

				return
			}

			require.NoError(t, err)
			require.Equal(
				t,
				row.expected,
				actualNames,
				"row: %d, expected names: %v, actual names: %v",
				i,
				row.expected,
				actualNames,
			)
		})
	}
}

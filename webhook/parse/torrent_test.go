package parse

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/unser-elefant/remnawave-go/webhook/payload"
)

func TestParseTorrentBlockerWebhook(t *testing.T) {
	p := &payload.RemnawaveWebhook{
		Scope: payload.ScopeTorrentBlocker,
		Event: payload.EventTorrentBlockerReport,
		Data: json.RawMessage(`{
			"node": {
				"uuid": "node-uuid",
				"id": 1,
				"name": "Germany-1",
				"address": "192.0.2.10",
				"countryCode": "DE",
				"isConnected": true
			},
			"user": {
				"id": 123,
				"username": "john",
				"status": "ACTIVE",
				"telegramId": 12345
			},
			"report": {
				"actionReport": {
					"blocked": true,
					"ip": "198.51.100.7",
					"blockDuration": 60,
					"willUnblockAt": "2026-03-07T16:03:48.986Z",
					"userId": "123",
					"processedAt": "2026-03-07T16:02:48.986Z"
				},
				"xrayReport": {
					"email": "123",
					"level": 0,
					"protocol": "bittorrent",
					"network": "tcp",
					"source": "198.51.100.7:51431",
					"destination": "203.0.113.5:59755",
					"routeTarget": null,
					"originalTarget": "tcp:203.0.113.5:59755",
					"inboundTag": "VLESS_TCP_REALITY",
					"inboundName": "vless",
					"inboundLocal": "192.0.2.10:443",
					"outboundTag": "RW_TB_OUTBOUND_BLOCK",
					"ts": 1772899368
				}
			}
		}`),
	}

	result, err := ParseTorrentBlockerWebhook(p)

	require.NoError(t, err)
	assert.Equal(t, "node-uuid", result.Node.UUID)
	assert.Equal(t, "Germany-1", result.Node.Name)
	assert.Equal(t, "DE", result.Node.CountryCode)
	assert.Equal(t, uint64(123), result.User.ID)
	assert.Equal(t, "john", result.User.Username)
	assert.Equal(t, int64(12345), result.User.TelegramID)
	assert.True(t, result.ActionReport.Blocked)
	assert.Equal(t, "198.51.100.7", result.ActionReport.IP)
	assert.Equal(t, float64(60), result.ActionReport.BlockDuration)
	assert.Equal(t, "2026-03-07T16:03:48.986Z", result.ActionReport.WillUnblockAt)
	assert.Equal(t, "123", result.ActionReport.UserID)
	assert.Equal(t, "2026-03-07T16:02:48.986Z", result.ActionReport.ProcessedAt)
	assert.Equal(t, "123", result.XrayReport.Email)
	require.NotNil(t, result.XrayReport.Level)
	assert.Equal(t, float64(0), *result.XrayReport.Level)
	assert.Equal(t, "bittorrent", result.XrayReport.Protocol)
	assert.Equal(t, "tcp", result.XrayReport.Network)
	assert.Equal(t, "198.51.100.7:51431", result.XrayReport.Source)
	assert.Equal(t, "203.0.113.5:59755", result.XrayReport.Destination)
	assert.Equal(t, "", result.XrayReport.RouteTarget)
	assert.Equal(t, "tcp:203.0.113.5:59755", result.XrayReport.OriginalTarget)
	assert.Equal(t, "VLESS_TCP_REALITY", result.XrayReport.InboundTag)
	assert.Equal(t, "vless", result.XrayReport.InboundName)
	assert.Equal(t, "192.0.2.10:443", result.XrayReport.InboundLocal)
	assert.Equal(t, "RW_TB_OUTBOUND_BLOCK", result.XrayReport.OutboundTag)
	assert.Equal(t, float64(1772899368), result.XrayReport.Timestamp)
}

func TestParseTorrentBlockerWebhook_InvalidPayload(t *testing.T) {
	p := &payload.RemnawaveWebhook{
		Data: json.RawMessage(`{"node":`),
	}

	_, err := ParseTorrentBlockerWebhook(p)

	require.Error(t, err)
	assert.ErrorContains(t, err, "parse torrent blocker data")
}

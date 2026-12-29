package parse

import (
	"fmt"

	"github.com/unser-elefant/remnawave-go/internal/mapper"
	"github.com/unser-elefant/remnawave-go/webhook/domain"
	"github.com/unser-elefant/remnawave-go/webhook/internal/model"
	"github.com/unser-elefant/remnawave-go/webhook/payload"
	"github.com/unser-elefant/remnawave-go/webhook/typed"
)

func ParseTorrentBlockerWebhook(p *payload.RemnawaveWebhook) (domain.TorrentBlockerReport, error) {
	dto, err := typed.ParseWebhookData[model.RemnawaveWebhookTorrentBlockerEventsData](p)
	if err != nil {
		return domain.TorrentBlockerReport{}, fmt.Errorf("parse torrent blocker data: %w", err)
	}

	return toDomainTorrentBlockerReport(&dto), nil
}

func toDomainTorrentBlockerReport(m *model.RemnawaveWebhookTorrentBlockerEventsData) domain.TorrentBlockerReport {
	if m == nil {
		return domain.TorrentBlockerReport{}
	}

	return domain.TorrentBlockerReport{
		Node: mapper.ToDomainNode(&m.Node),
		User: mapper.ToDomainUser(&m.User),
		ActionReport: domain.TorrentBlockerActionReport{
			Blocked:       m.Report.ActionReport.Blocked,
			IP:            m.Report.ActionReport.IP,
			BlockDuration: m.Report.ActionReport.BlockDuration,
			WillUnblockAt: m.Report.ActionReport.WillUnblockAt,
			UserID:        m.Report.ActionReport.UserID,
			ProcessedAt:   m.Report.ActionReport.ProcessedAt,
		},
		XrayReport: domain.TorrentBlockerXrayReport{
			Email:          stringValue(m.Report.XrayReport.Email),
			Level:          m.Report.XrayReport.Level,
			Protocol:       stringValue(m.Report.XrayReport.Protocol),
			Network:        m.Report.XrayReport.Network,
			Source:         stringValue(m.Report.XrayReport.Source),
			Destination:    m.Report.XrayReport.Destination,
			RouteTarget:    stringValue(m.Report.XrayReport.RouteTarget),
			OriginalTarget: stringValue(m.Report.XrayReport.OriginalTarget),
			InboundTag:     stringValue(m.Report.XrayReport.InboundTag),
			InboundName:    stringValue(m.Report.XrayReport.InboundName),
			InboundLocal:   stringValue(m.Report.XrayReport.InboundLocal),
			OutboundTag:    stringValue(m.Report.XrayReport.OutboundTag),
			Timestamp:      m.Report.XrayReport.Ts,
		},
	}
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

package domain

import "github.com/unser-elefant/remnawave-go/domain"

type TorrentBlockerActionReport struct {
	Blocked       bool
	IP            string
	BlockDuration float64
	WillUnblockAt string
	UserID        string
	ProcessedAt   string
}

type TorrentBlockerXrayReport struct {
	Email          string
	Level          *float64
	Protocol       string
	Network        string
	Source         string
	Destination    string
	RouteTarget    string
	OriginalTarget string
	InboundTag     string
	InboundName    string
	InboundLocal   string
	OutboundTag    string
	Timestamp      float64
}

type TorrentBlockerReport struct {
	Node         domain.Node
	User         domain.User
	ActionReport TorrentBlockerActionReport
	XrayReport   TorrentBlockerXrayReport
}

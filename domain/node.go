package domain

import "time"

type Node struct {
	UUID         string
	ID           int64
	Name         string
	Address      string
	Port         *int64
	CountryCode  string
	IsConnected  bool
	IsDisabled   bool
	IsConnecting bool
	Tags         []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

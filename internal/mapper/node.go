package mapper

import (
	"github.com/unser-elefant/remnawave-go/domain"
	"github.com/unser-elefant/remnawave-go/internal/api/model"
)

func ToDomainNode(m *model.Node) domain.Node {
	if m == nil {
		return domain.Node{}
	}

	return domain.Node{
		UUID:         m.UUID,
		ID:           m.ID,
		Name:         m.Name,
		Address:      m.Address,
		Port:         m.Port,
		CountryCode:  m.CountryCode,
		IsConnected:  m.IsConnected,
		IsDisabled:   m.IsDisabled,
		IsConnecting: m.IsConnecting,
		Tags:         append([]string(nil), m.Tags...),
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

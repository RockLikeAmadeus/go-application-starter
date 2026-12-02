// Package storageutil holds helpers shared by storage adapters.
package storageutil

import (
	"cmp"
	"slices"

	platformdomain "github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/domain"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/product/domain"
)

// WorkspaceItems returns the map's values in workspace, ordered by CreatedAt,
// then ID, which is the contract of ports.ItemRepository.FindAll.
func WorkspaceItems(itemsByID map[string]domain.Item, workspace platformdomain.WorkspaceID) []domain.Item {
	items := make([]domain.Item, 0, len(itemsByID))
	for _, item := range itemsByID {
		if item.WorkspaceID == workspace {
			items = append(items, item)
		}
	}
	slices.SortFunc(items, func(a, b domain.Item) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return items
}

package ports

import (
	"context"

	platformports "github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/ports"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/product/domain"
)

// ItemService is the driving port for the Item use cases. Every UI talks to
// the core exclusively through this interface, which is also implemented by
// the HTTP client adapter so CLI/TUI can run against a remote server.
type ItemService interface {
	CreateItem(ctx context.Context, name string) (domain.Item, error)
	GetItem(ctx context.Context, id string) (domain.Item, error)
	ListItems(ctx context.Context) ([]domain.Item, error)
	RenameItem(ctx context.Context, id, name string) (domain.Item, error)
	DeleteItem(ctx context.Context, id string) error
	ExportItems(ctx context.Context) ([]byte, error)
}

// ItemRepository is the driven port for persisting Items. FindAll orders them
// by CreatedAt, then ID. Every implementation must pass
// storagetest.RunItemRepositoryContract, which includes the workspace
// isolation suite.
type ItemRepository interface {
	platformports.WorkspaceRepository[domain.Item]
}

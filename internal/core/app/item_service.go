// Package app implements the driving ports (use cases) on top of the domain
// and the driven ports. It contains orchestration only; business rules live
// in the domain package.
package app

import (
	"context"
	"fmt"

	platformdomain "github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/domain"
	platformports "github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/ports"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/product/domain"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/product/ports"
)

// ItemService implements ports.ItemService.
type ItemService struct {
	repo                 ports.ItemRepository
	workspaces           platformports.WorkspaceResolver
	entitlementsProvider platformports.EntitlementsProvider
	clock                platformports.Clock
	ids                  platformports.IDGenerator
}

var _ ports.ItemService = (*ItemService)(nil)

// NewItemService wires the use cases to their driven ports.
func NewItemService(
	repo ports.ItemRepository,
	workspaces platformports.WorkspaceResolver,
	entitlementsProvider platformports.EntitlementsProvider,
	clock platformports.Clock,
	ids platformports.IDGenerator,
) *ItemService {
	return &ItemService{repo: repo, workspaces: workspaces, entitlementsProvider: entitlementsProvider, clock: clock, ids: ids}
}

// itemsLimit is the name of the plan limit on how many items a workspace has.
const itemsLimit = "items"

// itemExport is the key of the plan feature that exports a workspace's items.
const itemExport = "item-export"

// itemUsage returns the workspace's entitlements and how many items it has,
// for checking the items limit.
func (s *ItemService) itemUsage(ctx context.Context, workspace platformdomain.WorkspaceID) (platformdomain.Entitlements, int, error) {
	entitlements, err := s.entitlementsProvider.For(ctx, workspace)
	if err != nil {
		return platformdomain.Entitlements{}, 0, err
	}
	existing, err := s.repo.FindAll(ctx, workspace)
	if err != nil {
		return platformdomain.Entitlements{}, 0, fmt.Errorf("count items: %w", err)
	}
	return entitlements, len(existing), nil
}

func (s *ItemService) CreateItem(ctx context.Context, name string) (domain.Item, error) {
	workspace, err := s.workspaces.CurrentWorkspace(ctx)
	if err != nil {
		return domain.Item{}, err
	}
	entitlements, count, err := s.itemUsage(ctx, workspace)
	if err != nil {
		return domain.Item{}, err
	}
	if err := entitlements.CheckCreate(itemsLimit, count); err != nil {
		return domain.Item{}, err
	}
	item, err := domain.NewItem(workspace, s.ids.NewID(), name, s.clock.Now())
	if err != nil {
		return domain.Item{}, err
	}
	if err := s.repo.Save(ctx, item); err != nil {
		return domain.Item{}, fmt.Errorf("save item: %w", err)
	}
	return item, nil
}

func (s *ItemService) GetItem(ctx context.Context, id string) (domain.Item, error) {
	workspace, err := s.workspaces.CurrentWorkspace(ctx)
	if err != nil {
		return domain.Item{}, err
	}
	return s.repo.FindByID(ctx, workspace, id)
}

func (s *ItemService) ListItems(ctx context.Context) ([]domain.Item, error) {
	workspace, err := s.workspaces.CurrentWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.FindAll(ctx, workspace)
}

func (s *ItemService) RenameItem(ctx context.Context, id, name string) (domain.Item, error) {
	workspace, err := s.workspaces.CurrentWorkspace(ctx)
	if err != nil {
		return domain.Item{}, err
	}
	item, err := s.repo.FindByID(ctx, workspace, id)
	if err != nil {
		return domain.Item{}, err
	}
	entitlements, count, err := s.itemUsage(ctx, workspace)
	if err != nil {
		return domain.Item{}, err
	}
	if err := entitlements.CheckChange(itemsLimit, count); err != nil {
		return domain.Item{}, err
	}
	if err := item.Rename(name, s.clock.Now()); err != nil {
		return domain.Item{}, err
	}
	if err := s.repo.Save(ctx, item); err != nil {
		return domain.Item{}, fmt.Errorf("save item: %w", err)
	}
	return item, nil
}

func (s *ItemService) DeleteItem(ctx context.Context, id string) error {
	workspace, err := s.workspaces.CurrentWorkspace(ctx)
	if err != nil {
		return err
	}
	return s.repo.Delete(ctx, workspace, id)
}

// ExportItems encodes the workspace's items as CSV (domain.ItemsCSV), oldest
// first, as the repository's FindAll orders them. It's refused when the plan
// doesn't have item export, or can't be looked up.
func (s *ItemService) ExportItems(ctx context.Context) ([]byte, error) {
	workspace, err := s.workspaces.CurrentWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	entitlements, err := s.entitlementsProvider.For(ctx, workspace)
	if err != nil {
		return nil, err
	}
	if err := entitlements.CheckFeature(itemExport); err != nil {
		return nil, err
	}
	items, err := s.repo.FindAll(ctx, workspace)
	if err != nil {
		return nil, err
	}
	return domain.ItemsCSV(items), nil
}

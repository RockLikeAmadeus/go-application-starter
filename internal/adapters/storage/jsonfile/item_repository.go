package jsonfile

import (
	"context"
	"time"

	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/storage/storageutil"
	platformdomain "github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/domain"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/product/domain"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/product/ports"
)

const itemsTable = "items"

// itemRecord is the on-disk shape of an Item. Keeping it separate from the
// domain type lets the file format evolve independently.
type itemRecord struct {
	ID          string                     `json:"id"`
	WorkspaceID platformdomain.WorkspaceID `json:"workspaceId"`
	Name        string                     `json:"name"`
	CreatedAt   time.Time                  `json:"createdAt"`
	UpdatedAt   time.Time                  `json:"updatedAt"`
}

func toRecord(i domain.Item) itemRecord {
	return itemRecord{
		ID:          i.ID,
		WorkspaceID: i.WorkspaceID,
		Name:        i.Name,
		CreatedAt:   i.CreatedAt,
		UpdatedAt:   i.UpdatedAt,
	}
}

func (r itemRecord) toDomain() domain.Item {
	return domain.Item{
		ID:          r.ID,
		WorkspaceID: r.WorkspaceID,
		Name:        r.Name,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

// ItemRepository persists each Item to <dir>/items/<id>.json. Reads go to disk
// each time so the files stay the single source of truth and can be
// hand-edited while the process is stopped.
type ItemRepository struct {
	store *Store
}

var _ ports.ItemRepository = (*ItemRepository)(nil)

func NewItemRepository(store *Store) *ItemRepository {
	return &ItemRepository{store: store}
}

func (r *ItemRepository) Save(_ context.Context, item domain.Item) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	return writeRecord(r.store, itemsTable, item.ID, toRecord(item))
}

func (r *ItemRepository) FindByID(_ context.Context, workspace platformdomain.WorkspaceID, id string) (domain.Item, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	rec, err := r.workspaceRecord(workspace, id)
	if err != nil {
		return domain.Item{}, err
	}
	return rec.toDomain(), nil
}

func (r *ItemRepository) FindAll(_ context.Context, workspace platformdomain.WorkspaceID) ([]domain.Item, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	records, err := readRecords[itemRecord](r.store, itemsTable)
	if err != nil {
		return nil, err
	}
	items := make(map[string]domain.Item, len(records))
	for id, rec := range records {
		items[id] = rec.toDomain()
	}
	return storageutil.WorkspaceItems(items, workspace), nil
}

func (r *ItemRepository) Delete(_ context.Context, workspace platformdomain.WorkspaceID, id string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, err := r.workspaceRecord(workspace, id); err != nil {
		return err
	}
	return deleteRecord(r.store, itemsTable, id)
}

// workspaceRecord returns the workspace's record with the given ID, from that
// record's own file. A record in another workspace is treated as missing.
func (r *ItemRepository) workspaceRecord(workspace platformdomain.WorkspaceID, id string) (itemRecord, error) {
	rec, err := readRecord[itemRecord](r.store, itemsTable, id)
	if err != nil {
		return itemRecord{}, err
	}
	if rec.WorkspaceID != workspace {
		return itemRecord{}, platformdomain.ErrNotFound
	}
	return rec, nil
}

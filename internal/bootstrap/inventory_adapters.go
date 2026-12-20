package bootstrap

import (
	"context"

	inventorydomain "github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	materialdomain "github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	uomdomain "github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
)

type inventoryMaterialAdapter struct {
	matRepo  materialdomain.MaterialRepository
	prodRepo materialdomain.ProductRepository
	convRepo materialdomain.MaterialConversionRepository
}

func (a *inventoryMaterialAdapter) GetMaterialByID(ctx context.Context, id string) (*inventorydomain.MaterialSummary, error) {
	m, err := a.matRepo.GetByID(ctx, id)
	if err != nil || m == nil {
		return nil, err
	}
	return toInventoryMaterialSummary(m), nil
}

func (a *inventoryMaterialAdapter) GetMaterialsByIDs(ctx context.Context, ids []string) ([]*inventorydomain.MaterialSummary, error) {
	items, err := a.matRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*inventorydomain.MaterialSummary, len(items))
	for i, m := range items {
		out[i] = toInventoryMaterialSummary(m)
	}
	return out, nil
}

func (a *inventoryMaterialAdapter) SearchMaterialIDs(ctx context.Context, search string, categoryID, brandID *string) ([]string, error) {
	return a.matRepo.SearchIDs(ctx, materialdomain.MaterialFilter{
		Search:     search,
		CategoryID: categoryID,
		BrandID:    brandID,
	})
}

func (a *inventoryMaterialAdapter) GetProductsByIDs(ctx context.Context, ids []string) ([]*inventorydomain.ProductSummary, error) {
	items, err := a.prodRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*inventorydomain.ProductSummary, len(items))
	for i, p := range items {
		out[i] = &inventorydomain.ProductSummary{
			ID:         p.ID,
			Name:       p.Name,
			CategoryID: p.CategoryID,
			BrandID:    p.BrandID,
		}
	}
	return out, nil
}

func (a *inventoryMaterialAdapter) GetConversionsByMaterialID(ctx context.Context, materialID string) ([]*inventorydomain.ConversionSummary, error) {
	items, err := a.convRepo.GetByMaterialID(ctx, materialID)
	if err != nil {
		return nil, err
	}
	out := make([]*inventorydomain.ConversionSummary, len(items))
	for i, c := range items {
		out[i] = &inventorydomain.ConversionSummary{
			MaterialID:       c.MaterialID,
			UoMID:            c.UoMID,
			ConversionFactor: c.ConversionFactor,
		}
	}
	return out, nil
}

func (a *inventoryMaterialAdapter) GetConversionsByMaterialIDs(ctx context.Context, materialIDs []string) ([]*inventorydomain.ConversionSummary, error) {
	items, err := a.convRepo.GetByMaterialIDs(ctx, materialIDs)
	if err != nil {
		return nil, err
	}
	out := make([]*inventorydomain.ConversionSummary, len(items))
	for i, c := range items {
		out[i] = &inventorydomain.ConversionSummary{
			MaterialID:       c.MaterialID,
			UoMID:            c.UoMID,
			ConversionFactor: c.ConversionFactor,
		}
	}
	return out, nil
}

func toInventoryMaterialSummary(m *materialdomain.Material) *inventorydomain.MaterialSummary {
	return &inventorydomain.MaterialSummary{
		ID:          m.ID,
		ProductID:   m.ProductID,
		SKU:         m.SKU,
		VariantName: m.VariantName,
		BaseUoMID:   m.BaseUoMID,
		MinStock:    m.MinStock,
	}
}

type inventoryUoMAdapter struct {
	uomRepo uomdomain.UoMRepository
}

func (a *inventoryUoMAdapter) GetUoMByID(ctx context.Context, id string) (*inventorydomain.UoMSummary, error) {
	u, err := a.uomRepo.GetByID(ctx, id)
	if err != nil || u == nil {
		return nil, err
	}
	return &inventorydomain.UoMSummary{
		ID:           u.ID,
		Code:         u.Code,
		Name:         u.Name,
		AllowDecimal: u.AllowDecimal,
	}, nil
}

func (a *inventoryUoMAdapter) GetUoMsByIDs(ctx context.Context, ids []string) ([]*inventorydomain.UoMSummary, error) {
	items, err := a.uomRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*inventorydomain.UoMSummary, len(items))
	for i, u := range items {
		out[i] = &inventorydomain.UoMSummary{
			ID:           u.ID,
			Code:         u.Code,
			Name:         u.Name,
			AllowDecimal: u.AllowDecimal,
		}
	}
	return out, nil
}

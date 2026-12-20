package bootstrap

import (
	"context"

	invdomain "github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	invusecase "github.com/bagusyanuar/flex-be/internal/modules/inventory/usecase"
	materialdomain "github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	purchasedomain "github.com/bagusyanuar/flex-be/internal/modules/purchase/domain"
	supplierdomain "github.com/bagusyanuar/flex-be/internal/modules/supplier/domain"
	uomdomain "github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
)

type purchaseSupplierAdapter struct {
	repo supplierdomain.SupplierRepository
}

func (a *purchaseSupplierAdapter) GetSupplierByID(ctx context.Context, id string) (*purchasedomain.SupplierSummary, error) {
	s, err := a.repo.GetByID(ctx, id)
	if err != nil || s == nil {
		return nil, err
	}
	return &purchasedomain.SupplierSummary{
		ID:       s.ID,
		Name:     s.Name,
		IsActive: s.Status == supplierdomain.StatusActive,
	}, nil
}

func (a *purchaseSupplierAdapter) GetSuppliersByIDs(ctx context.Context, ids []string) ([]*purchasedomain.SupplierSummary, error) {
	items, err := a.repo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*purchasedomain.SupplierSummary, len(items))
	for i, s := range items {
		out[i] = &purchasedomain.SupplierSummary{
			ID:       s.ID,
			Name:     s.Name,
			IsActive: s.Status == supplierdomain.StatusActive,
		}
	}
	return out, nil
}

type purchaseMaterialAdapter struct {
	matRepo materialdomain.MaterialRepository
}

func (a *purchaseMaterialAdapter) GetMaterialsByIDs(ctx context.Context, ids []string) ([]*purchasedomain.MaterialSummary, error) {
	items, err := a.matRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*purchasedomain.MaterialSummary, len(items))
	for i, m := range items {
		out[i] = &purchasedomain.MaterialSummary{
			ID:          m.ID,
			SKU:         m.SKU,
			VariantName: m.VariantName,
		}
	}
	return out, nil
}

type purchaseUoMAdapter struct {
	uomRepo uomdomain.UoMRepository
}

func (a *purchaseUoMAdapter) GetUoMsByIDs(ctx context.Context, ids []string) ([]*purchasedomain.UoMSummary, error) {
	items, err := a.uomRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*purchasedomain.UoMSummary, len(items))
	for i, u := range items {
		out[i] = &purchasedomain.UoMSummary{
			ID:   u.ID,
			Code: u.Code,
		}
	}
	return out, nil
}

type purchaseStockMutatorAdapter struct {
	stockUC *invusecase.StockUsecase
}

func (a *purchaseStockMutatorAdapter) PostPurchaseIn(ctx context.Context, items []purchasedomain.StockMovementItem) error {
	return a.post(ctx, invdomain.MovementPurchaseIn, items)
}

func (a *purchaseStockMutatorAdapter) PostPurchaseVoid(ctx context.Context, items []purchasedomain.StockMovementItem) error {
	return a.post(ctx, invdomain.MovementPurchaseVoid, items)
}

func (a *purchaseStockMutatorAdapter) post(ctx context.Context, mt invdomain.MovementType, items []purchasedomain.StockMovementItem) error {
	inputs := make([]invusecase.RecordStockMovementInput, len(items))
	for i, item := range items {
		inputs[i] = invusecase.RecordStockMovementInput{
			MaterialID:      item.MaterialID,
			MovementType:    mt,
			ReferenceType:   invdomain.ReferencePurchase,
			ReferenceID:     item.ReferenceID,
			ReferenceNumber: item.ReferenceNumber,
			UoMID:           item.UoMID,
			QtyInput:        item.Qty,
			Notes:           item.Notes,
			CreatedBy:       item.CreatedBy,
		}
	}
	return a.stockUC.RecordMovements(ctx, inputs)
}

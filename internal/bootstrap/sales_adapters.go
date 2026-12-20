package bootstrap

import (
	"context"

	customerdomain "github.com/bagusyanuar/flex-be/internal/modules/customer/domain"
	invdomain "github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	invusecase "github.com/bagusyanuar/flex-be/internal/modules/inventory/usecase"
	materialdomain "github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	salesdomain "github.com/bagusyanuar/flex-be/internal/modules/sales/domain"
	uomdomain "github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
)

type salesCustomerAdapter struct {
	repo customerdomain.CustomerRepository
}

func (a *salesCustomerAdapter) GetCustomerByID(ctx context.Context, id string) (*salesdomain.CustomerSummary, error) {
	c, err := a.repo.GetByID(ctx, id)
	if err != nil || c == nil {
		return nil, err
	}
	return &salesdomain.CustomerSummary{
		ID:       c.ID,
		Name:     c.Name,
		IsActive: c.Status == customerdomain.StatusActive,
	}, nil
}

type salesMaterialAdapter struct {
	matRepo materialdomain.MaterialRepository
}

func (a *salesMaterialAdapter) GetMaterialsByIDs(ctx context.Context, ids []string) ([]*salesdomain.MaterialSummary, error) {
	items, err := a.matRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*salesdomain.MaterialSummary, len(items))
	for i, m := range items {
		out[i] = &salesdomain.MaterialSummary{
			ID:          m.ID,
			SKU:         m.SKU,
			VariantName: m.VariantName,
		}
	}
	return out, nil
}

type salesUoMAdapter struct {
	uomRepo uomdomain.UoMRepository
}

func (a *salesUoMAdapter) GetUoMsByIDs(ctx context.Context, ids []string) ([]*salesdomain.UoMSummary, error) {
	items, err := a.uomRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*salesdomain.UoMSummary, len(items))
	for i, u := range items {
		out[i] = &salesdomain.UoMSummary{
			ID:   u.ID,
			Code: u.Code,
		}
	}
	return out, nil
}

type salesStockMutatorAdapter struct {
	stockUC *invusecase.StockUsecase
}

func (a *salesStockMutatorAdapter) PostSalesOut(ctx context.Context, items []salesdomain.StockMovementItem) error {
	return a.post(ctx, invdomain.MovementSalesOut, items)
}

func (a *salesStockMutatorAdapter) PostSalesVoid(ctx context.Context, items []salesdomain.StockMovementItem) error {
	return a.post(ctx, invdomain.MovementSalesVoid, items)
}

func (a *salesStockMutatorAdapter) post(ctx context.Context, mt invdomain.MovementType, items []salesdomain.StockMovementItem) error {
	inputs := make([]invusecase.RecordStockMovementInput, len(items))
	for i, item := range items {
		inputs[i] = invusecase.RecordStockMovementInput{
			MaterialID:      item.MaterialID,
			MovementType:    mt,
			ReferenceType:   invdomain.ReferenceSales,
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

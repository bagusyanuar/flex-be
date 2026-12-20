package usecase

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/purchase/domain"
	"github.com/bagusyanuar/flex-be/pkg/money"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

// PurchaseUsecase handles direct purchase workflows, inventory stock-in/void, and supplier debt payments.
type PurchaseUsecase struct {
	repo           domain.PurchaseRepository
	supplierReader domain.SupplierReader
	materialReader domain.MaterialReader
	uomReader      domain.UoMReader
	stockMutator   domain.StockMutator
	txManager      trx.Manager
	log            *zap.Logger
}

// NewPurchaseUsecase creates a new PurchaseUsecase instance.
func NewPurchaseUsecase(
	repo domain.PurchaseRepository,
	supplierReader domain.SupplierReader,
	materialReader domain.MaterialReader,
	uomReader domain.UoMReader,
	stockMutator domain.StockMutator,
	txManager trx.Manager,
	log *zap.Logger,
) *PurchaseUsecase {
	return &PurchaseUsecase{
		repo:           repo,
		supplierReader: supplierReader,
		materialReader: materialReader,
		uomReader:      uomReader,
		stockMutator:   stockMutator,
		txManager:      txManager,
		log:            log,
	}
}

// List returns paginated purchase summaries enriched with supplier names.
func (uc *PurchaseUsecase) List(ctx context.Context, filter domain.PurchaseFilter, params response.PaginationParams) ([]PurchaseSummaryView, int64, error) {
	items, total, err := uc.repo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, err
	}
	if len(items) == 0 {
		return []PurchaseSummaryView{}, total, nil
	}

	views := make([]PurchaseSummaryView, len(items))
	for i, p := range items {
		views[i] = toSummaryView(p)
	}
	return views, total, nil
}

// GetByID returns a detailed purchase view with enriched line items and payment history.
func (uc *PurchaseUsecase) GetByID(ctx context.Context, id string) (*PurchaseDetailView, error) {
	p, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	items, err := uc.repo.GetItemsByPurchaseID(ctx, id)
	if err != nil {
		return nil, err
	}
	payments, err := uc.repo.GetPaymentsByPurchaseID(ctx, id)
	if err != nil {
		return nil, err
	}

	matIDSet := make(map[string]struct{}, len(items))
	uomIDSet := make(map[string]struct{}, len(items))
	for _, item := range items {
		matIDSet[item.MaterialID] = struct{}{}
		uomIDSet[item.UoMID] = struct{}{}
	}

	matMap, err := uc.fetchMaterialMap(ctx, mapKeys(matIDSet))
	if err != nil {
		return nil, err
	}
	uomMap, err := uc.fetchUoMMap(ctx, mapKeys(uomIDSet))
	if err != nil {
		return nil, err
	}

	itemViews := make([]PurchaseItemView, len(items))
	for i, item := range items {
		sku, variantName, uomCode := "", "", ""
		if m, ok := matMap[item.MaterialID]; ok {
			sku = m.SKU
			variantName = m.VariantName
		}
		if u, ok := uomMap[item.UoMID]; ok {
			uomCode = u.Code
		}
		itemViews[i] = PurchaseItemView{
			ID:             item.ID,
			MaterialID:     item.MaterialID,
			SKU:            sku,
			VariantName:    variantName,
			UoMID:          item.UoMID,
			UoMCode:        uomCode,
			Qty:            item.Qty,
			UnitPrice:      item.UnitPrice,
			DiscountAmount: item.DiscountAmount,
			Subtotal:       item.Subtotal,
			Notes:          item.Notes,
		}
	}

	paymentViews := make([]PurchasePaymentView, len(payments))
	for i, pay := range payments {
		paymentViews[i] = PurchasePaymentView{
			ID:              pay.ID,
			PaymentNumber:   pay.PaymentNumber,
			PaymentDate:     pay.PaymentDate,
			Amount:          pay.Amount,
			PaymentMethod:   pay.PaymentMethod,
			ReferenceNumber: pay.ReferenceNumber,
			Notes:           pay.Notes,
			CreatedBy:       pay.CreatedBy,
			CreatedAt:       pay.CreatedAt,
		}
	}

	return &PurchaseDetailView{
		PurchaseSummaryView: toSummaryView(p),
		Items:               itemViews,
		Payments:            paymentViews,
	}, nil
}

// Create creates a new DRAFT purchase or immediately confirms it if AutoConfirm is true.
func (uc *PurchaseUsecase) Create(ctx context.Context, userID string, input CreatePurchaseInput) (*PurchaseDetailView, error) {
	supplierID, supplierName, err := uc.resolveSupplier(ctx, input.SupplierID, input.SupplierName)
	if err != nil {
		return nil, err
	}
	if err := uc.validateItemsExist(ctx, input.Items); err != nil {
		return nil, err
	}

	var createdID string
	err = uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		var purchase *domain.Purchase
		var builtItems []*domain.PurchaseItem

		for attempt := 0; attempt < 5; attempt++ {
			count, err := uc.repo.CountPurchasesByMonth(txCtx, now.Year(), now.Month())
			if err != nil {
				return err
			}
			number := fmt.Sprintf("PUR-%s-%04d", now.Format("200601"), count+1+int64(attempt))

			p, items, err := buildPurchaseEntity(number, supplierID, supplierName, input.SupplierInvoiceNumber, input.PurchaseDate, input.DueDate, input.DiscountAmount, input.Notes, userID, input.Items)
			if err != nil {
				return err
			}

			if err := uc.repo.Create(txCtx, p, items); err != nil {
				if isDuplicateKeyErr(err, "uq_purchases_number_active") {
					continue
				}
				return err
			}
			purchase = p
			builtItems = items
			break
		}
		if purchase == nil {
			return fmt.Errorf("failed to generate unique purchase number")
		}

		if input.AutoConfirm {
			if err := uc.confirmPurchaseTx(txCtx, purchase, builtItems, userID); err != nil {
				return err
			}
		}

		createdID = purchase.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, createdID)
}

// Update replaces header fields and batch items of a DRAFT purchase.
func (uc *PurchaseUsecase) Update(ctx context.Context, id string, input UpdatePurchaseInput) (*PurchaseDetailView, error) {
	supplierID, supplierName, err := uc.resolveSupplier(ctx, input.SupplierID, input.SupplierName)
	if err != nil {
		return nil, err
	}
	if err := uc.validateItemsExist(ctx, input.Items); err != nil {
		return nil, err
	}

	err = uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		existing, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing.Status != domain.PurchaseStatusDraft {
			return domain.ErrInvalidPurchaseState
		}

		rebuilt, items, err := buildPurchaseEntity(existing.PurchaseNumber, supplierID, supplierName, input.SupplierInvoiceNumber, input.PurchaseDate, input.DueDate, input.DiscountAmount, input.Notes, existing.CreatedBy, input.Items)
		if err != nil {
			return err
		}
		rebuilt.ID = existing.ID
		rebuilt.CreatedAt = existing.CreatedAt
		for _, item := range items {
			item.PurchaseID = existing.ID
		}

		return uc.repo.UpdateWithItems(txCtx, rebuilt, items)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// Delete soft-deletes a DRAFT purchase.
func (uc *PurchaseUsecase) Delete(ctx context.Context, id string) error {
	return uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		existing, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing.Status != domain.PurchaseStatusDraft {
			return domain.ErrInvalidPurchaseState
		}
		return uc.repo.Delete(txCtx, id)
	})
}

// Confirm transitions a DRAFT purchase to CONFIRMED and posts PURCHASE_IN movements to inventory.
func (uc *PurchaseUsecase) Confirm(ctx context.Context, id, userID string) (*PurchaseDetailView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		purchase, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if purchase.Status != domain.PurchaseStatusDraft {
			return domain.ErrInvalidPurchaseState
		}
		items, err := uc.repo.GetItemsByPurchaseID(txCtx, id)
		if err != nil {
			return err
		}
		return uc.confirmPurchaseTx(txCtx, purchase, items, userID)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// Cancel transitions a CONFIRMED purchase to CANCELLED and posts PURCHASE_VOID to inventory.
func (uc *PurchaseUsecase) Cancel(ctx context.Context, id, userID string, reason *string) (*PurchaseDetailView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		purchase, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if purchase.Status != domain.PurchaseStatusConfirmed {
			return domain.ErrInvalidPurchaseState
		}
		if purchase.PaidAmount.Amount() > 0 {
			return domain.ErrCannotCancelWithPaid
		}

		items, err := uc.repo.GetItemsByPurchaseID(txCtx, id)
		if err != nil {
			return err
		}
		movements := toStockMovementItems(purchase, items, userID)
		if err := uc.stockMutator.PostPurchaseVoid(txCtx, movements); err != nil {
			return err
		}

		now := time.Now()
		purchase.Status = domain.PurchaseStatusCancelled
		purchase.CancelledBy = &userID
		purchase.CancelledAt = &now
		purchase.CancellationReason = reason
		purchase.UpdatedAt = now
		return uc.repo.UpdateStatus(txCtx, purchase)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// RecordPayment records a supplier debt payment and updates PaidAmount, RemainingAmount, and PaymentStatus.
func (uc *PurchaseUsecase) RecordPayment(ctx context.Context, id, userID string, input RecordPurchasePaymentInput) (*PurchaseDetailView, error) {
	if !input.PaymentMethod.IsValid() {
		return nil, domain.ErrInvalidPaymentMethod
	}
	if input.Amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		purchase, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if purchase.Status != domain.PurchaseStatusConfirmed {
			return domain.ErrInvalidPurchaseState
		}
		if input.Amount > purchase.RemainingAmount.Amount() {
			return domain.ErrPaymentExceedsBalance
		}

		payMoney, err := money.New(input.Amount, purchase.TotalAmount.Currency())
		if err != nil {
			return domain.ErrInvalidAmount
		}

		now := time.Now().UTC()
		created := false
		for attempt := 0; attempt < 5; attempt++ {
			count, err := uc.repo.CountPaymentsByMonth(txCtx, now.Year(), now.Month())
			if err != nil {
				return err
			}
			payNum := fmt.Sprintf("PAY-PUR-%s-%04d", now.Format("200601"), count+1+int64(attempt))
			payment := domain.NewPurchasePayment(payNum, purchase.ID, input.PaymentDate, payMoney, input.PaymentMethod, input.ReferenceNumber, input.Notes, userID)
			if err := uc.repo.CreatePayment(txCtx, payment); err != nil {
				if isDuplicateKeyErr(err, "uq_purchase_payments_number") {
					continue
				}
				return err
			}
			created = true
			break
		}
		if !created {
			return fmt.Errorf("failed to generate unique payment number")
		}

		newPaid, err := purchase.PaidAmount.Add(payMoney)
		if err != nil {
			return err
		}
		purchase.PaidAmount = newPaid
		purchase.RecalculatePaymentStatus()
		purchase.UpdatedAt = now
		return uc.repo.UpdateStatus(txCtx, purchase)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

func (uc *PurchaseUsecase) confirmPurchaseTx(ctx context.Context, purchase *domain.Purchase, items []*domain.PurchaseItem, userID string) error {
	movements := toStockMovementItems(purchase, items, userID)
	if err := uc.stockMutator.PostPurchaseIn(ctx, movements); err != nil {
		return err
	}
	now := time.Now()
	purchase.Status = domain.PurchaseStatusConfirmed
	purchase.ConfirmedBy = &userID
	purchase.ConfirmedAt = &now
	purchase.UpdatedAt = now
	return uc.repo.UpdateStatus(ctx, purchase)
}

func buildPurchaseEntity(
	number string,
	supplierID *string,
	supplierName string,
	supplierInvoiceNumber *string,
	purchaseDate time.Time,
	dueDate *time.Time,
	headerDiscount int64,
	notes *string,
	createdBy string,
	itemInputs []PurchaseItemInput,
) (*domain.Purchase, []*domain.PurchaseItem, error) {
	if len(itemInputs) == 0 {
		return nil, nil, domain.ErrEmptyPurchaseItems
	}
	if headerDiscount < 0 {
		return nil, nil, domain.ErrInvalidAmount
	}

	tempPurchaseID := ""
	items := make([]*domain.PurchaseItem, 0, len(itemInputs))
	var subtotalSum int64

	for _, in := range itemInputs {
		if in.Qty.LessThanOrEqual(decimal.Zero) {
			return nil, nil, domain.ErrInvalidQuantity
		}
		if in.UnitPrice < 0 || in.DiscountAmount < 0 {
			return nil, nil, domain.ErrInvalidAmount
		}

		gross := int64(math.Round(in.Qty.Mul(decimal.NewFromInt(in.UnitPrice)).InexactFloat64()))
		if in.DiscountAmount > gross {
			return nil, nil, domain.ErrDiscountExceedsTotal
		}
		lineSub := gross - in.DiscountAmount
		subtotalSum += lineSub

		unitMoney := money.IDR(in.UnitPrice)
		discMoney := money.IDR(in.DiscountAmount)
		subMoney := money.IDR(lineSub)
		items = append(items, domain.NewPurchaseItem(tempPurchaseID, in.MaterialID, in.UoMID, in.Qty, unitMoney, discMoney, subMoney, in.Notes))
	}

	if headerDiscount > subtotalSum {
		return nil, nil, domain.ErrDiscountExceedsTotal
	}
	totalAmt := subtotalSum - headerDiscount

	purchase := domain.NewPurchase(
		number,
		supplierID,
		supplierName,
		supplierInvoiceNumber,
		purchaseDate,
		dueDate,
		money.IDR(subtotalSum),
		money.IDR(headerDiscount),
		money.IDR(totalAmt),
		notes,
		createdBy,
	)
	for _, item := range items {
		item.PurchaseID = purchase.ID
	}
	return purchase, items, nil
}

func (uc *PurchaseUsecase) resolveSupplier(ctx context.Context, supplierID, supplierName *string) (*string, string, error) {
	if supplierID != nil && strings.TrimSpace(*supplierID) != "" {
		id := strings.TrimSpace(*supplierID)
		sup, err := uc.supplierReader.GetSupplierByID(ctx, id)
		if err != nil {
			return nil, "", err
		}
		if sup == nil {
			return nil, "", domain.ErrSupplierNotFound
		}
		if !sup.IsActive {
			return nil, "", domain.ErrSupplierInactive
		}
		return &id, sup.Name, nil
	}
	if supplierName != nil && strings.TrimSpace(*supplierName) != "" {
		return nil, strings.TrimSpace(*supplierName), nil
	}
	return nil, "", domain.ErrSupplierRequired
}

func (uc *PurchaseUsecase) validateItemsExist(ctx context.Context, items []PurchaseItemInput) error {
	if len(items) == 0 {
		return domain.ErrEmptyPurchaseItems
	}
	matIDSet := make(map[string]struct{}, len(items))
	uomIDSet := make(map[string]struct{}, len(items))
	for _, item := range items {
		matIDSet[item.MaterialID] = struct{}{}
		uomIDSet[item.UoMID] = struct{}{}
	}
	mats, err := uc.materialReader.GetMaterialsByIDs(ctx, mapKeys(matIDSet))
	if err != nil {
		return err
	}
	if len(mats) != len(matIDSet) {
		return domain.ErrMaterialNotFound
	}
	uoms, err := uc.uomReader.GetUoMsByIDs(ctx, mapKeys(uomIDSet))
	if err != nil {
		return err
	}
	if len(uoms) != len(uomIDSet) {
		return domain.ErrUoMNotFound
	}
	return nil
}

func (uc *PurchaseUsecase) fetchSupplierMap(ctx context.Context, ids []string) (map[string]*domain.SupplierSummary, error) {
	if len(ids) == 0 {
		return map[string]*domain.SupplierSummary{}, nil
	}
	items, err := uc.supplierReader.GetSuppliersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	res := make(map[string]*domain.SupplierSummary, len(items))
	for _, item := range items {
		res[item.ID] = item
	}
	return res, nil
}

func (uc *PurchaseUsecase) fetchMaterialMap(ctx context.Context, ids []string) (map[string]*domain.MaterialSummary, error) {
	if len(ids) == 0 {
		return map[string]*domain.MaterialSummary{}, nil
	}
	items, err := uc.materialReader.GetMaterialsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	res := make(map[string]*domain.MaterialSummary, len(items))
	for _, item := range items {
		res[item.ID] = item
	}
	return res, nil
}

func (uc *PurchaseUsecase) fetchUoMMap(ctx context.Context, ids []string) (map[string]*domain.UoMSummary, error) {
	if len(ids) == 0 {
		return map[string]*domain.UoMSummary{}, nil
	}
	items, err := uc.uomReader.GetUoMsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	res := make(map[string]*domain.UoMSummary, len(items))
	for _, item := range items {
		res[item.ID] = item
	}
	return res, nil
}

func toSummaryView(p *domain.Purchase) PurchaseSummaryView {
	return PurchaseSummaryView{
		ID:                    p.ID,
		PurchaseNumber:        p.PurchaseNumber,
		SupplierID:            p.SupplierID,
		SupplierName:          p.SupplierName,
		SupplierInvoiceNumber: p.SupplierInvoiceNumber,
		PurchaseDate:          p.PurchaseDate,
		DueDate:               p.DueDate,
		SubtotalAmount:        p.SubtotalAmount,
		DiscountAmount:        p.DiscountAmount,
		TotalAmount:           p.TotalAmount,
		PaidAmount:            p.PaidAmount,
		RemainingAmount:       p.RemainingAmount,
		Status:                p.Status,
		PaymentStatus:         p.PaymentStatus,
		Notes:                 p.Notes,
		CreatedBy:             p.CreatedBy,
		ConfirmedBy:           p.ConfirmedBy,
		ConfirmedAt:           p.ConfirmedAt,
		CancelledBy:           p.CancelledBy,
		CancelledAt:           p.CancelledAt,
		CancellationReason:    p.CancellationReason,
		CreatedAt:             p.CreatedAt,
		UpdatedAt:             p.UpdatedAt,
	}
}

func toStockMovementItems(p *domain.Purchase, items []*domain.PurchaseItem, userID string) []domain.StockMovementItem {
	out := make([]domain.StockMovementItem, len(items))
	for i, item := range items {
		out[i] = domain.StockMovementItem{
			MaterialID:      item.MaterialID,
			UoMID:           item.UoMID,
			Qty:             item.Qty,
			ReferenceID:     p.ID,
			ReferenceNumber: p.PurchaseNumber,
			Notes:           p.Notes,
			CreatedBy:       userID,
		}
	}
	return out
}

func mapKeys(set map[string]struct{}) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	return keys
}

func isDuplicateKeyErr(err error, constraint string) bool {
	msg := err.Error()
	return strings.Contains(msg, constraint) || strings.Contains(msg, "duplicate key")
}

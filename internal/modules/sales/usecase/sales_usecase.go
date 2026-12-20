package usecase

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/sales/domain"
	"github.com/bagusyanuar/flex-be/pkg/money"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

// SalesUsecase handles direct sales workflows, inventory stock-out/void, and customer receivable payments.
type SalesUsecase struct {
	repo           domain.SalesRepository
	customerReader domain.CustomerReader
	materialReader domain.MaterialReader
	uomReader      domain.UoMReader
	stockMutator   domain.StockMutator
	txManager      trx.Manager
	log            *zap.Logger
}

// NewSalesUsecase creates a new SalesUsecase instance.
func NewSalesUsecase(
	repo domain.SalesRepository,
	customerReader domain.CustomerReader,
	materialReader domain.MaterialReader,
	uomReader domain.UoMReader,
	stockMutator domain.StockMutator,
	txManager trx.Manager,
	log *zap.Logger,
) *SalesUsecase {
	return &SalesUsecase{
		repo:           repo,
		customerReader: customerReader,
		materialReader: materialReader,
		uomReader:      uomReader,
		stockMutator:   stockMutator,
		txManager:      txManager,
		log:            log,
	}
}

// List returns paginated sales summaries.
func (uc *SalesUsecase) List(ctx context.Context, filter domain.SalesFilter, params response.PaginationParams) ([]SalesSummaryView, int64, error) {
	items, total, err := uc.repo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, err
	}
	views := make([]SalesSummaryView, len(items))
	for i, s := range items {
		views[i] = toSummaryView(s)
	}
	return views, total, nil
}

// GetByID returns a detailed sale view with enriched line items and payment history.
func (uc *SalesUsecase) GetByID(ctx context.Context, id string) (*SalesDetailView, error) {
	s, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	items, err := uc.repo.GetItemsBySalesID(ctx, id)
	if err != nil {
		return nil, err
	}
	payments, err := uc.repo.GetPaymentsBySalesID(ctx, id)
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

	itemViews := make([]SalesItemView, len(items))
	for i, item := range items {
		sku, variantName, uomCode := "", "", ""
		if m, ok := matMap[item.MaterialID]; ok {
			sku = m.SKU
			variantName = m.VariantName
		}
		if u, ok := uomMap[item.UoMID]; ok {
			uomCode = u.Code
		}
		itemViews[i] = SalesItemView{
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

	paymentViews := make([]SalesPaymentView, len(payments))
	for i, pay := range payments {
		paymentViews[i] = SalesPaymentView{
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

	return &SalesDetailView{
		SalesSummaryView: toSummaryView(s),
		Items:            itemViews,
		Payments:         paymentViews,
	}, nil
}

// Create creates a new DRAFT sale or immediately confirms it if AutoConfirm is true.
func (uc *SalesUsecase) Create(ctx context.Context, userID string, input CreateSalesInput) (*SalesDetailView, error) {
	customerID, customerName, err := uc.resolveCustomer(ctx, input.CustomerID, input.CustomerName)
	if err != nil {
		return nil, err
	}
	if err := uc.validateItemsExist(ctx, input.Items); err != nil {
		return nil, err
	}

	var createdID string
	err = uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		var sale *domain.Sale
		var builtItems []*domain.SalesItem

		for attempt := 0; attempt < 5; attempt++ {
			count, err := uc.repo.CountSalesByMonth(txCtx, now.Year(), now.Month())
			if err != nil {
				return err
			}
			number := fmt.Sprintf("SLS-%s-%04d", now.Format("200601"), count+1+int64(attempt))

			s, items, err := buildSalesEntity(number, customerID, customerName, input.SalesDate, input.DueDate, input.DiscountAmount, input.Notes, userID, input.Items)
			if err != nil {
				return err
			}

			if err := uc.repo.Create(txCtx, s, items); err != nil {
				if isDuplicateKeyErr(err, "uq_sales_number_active") {
					continue
				}
				return err
			}
			sale = s
			builtItems = items
			break
		}
		if sale == nil {
			return fmt.Errorf("failed to generate unique sales number")
		}

		if input.AutoConfirm {
			if err := uc.confirmSalesTx(txCtx, sale, builtItems, userID); err != nil {
				return err
			}
		}

		createdID = sale.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, createdID)
}

// Update replaces header fields and batch items of a DRAFT sale.
func (uc *SalesUsecase) Update(ctx context.Context, id string, input UpdateSalesInput) (*SalesDetailView, error) {
	customerID, customerName, err := uc.resolveCustomer(ctx, input.CustomerID, input.CustomerName)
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
		if existing.Status != domain.SalesStatusDraft {
			return domain.ErrInvalidSalesState
		}

		rebuilt, items, err := buildSalesEntity(existing.SalesNumber, customerID, customerName, input.SalesDate, input.DueDate, input.DiscountAmount, input.Notes, existing.CreatedBy, input.Items)
		if err != nil {
			return err
		}
		rebuilt.ID = existing.ID
		rebuilt.CreatedAt = existing.CreatedAt
		for _, item := range items {
			item.SalesID = existing.ID
		}

		return uc.repo.UpdateWithItems(txCtx, rebuilt, items)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// Delete soft-deletes a DRAFT sale.
func (uc *SalesUsecase) Delete(ctx context.Context, id string) error {
	return uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		existing, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing.Status != domain.SalesStatusDraft {
			return domain.ErrInvalidSalesState
		}
		return uc.repo.Delete(txCtx, id)
	})
}

// Confirm transitions a DRAFT sale to CONFIRMED and posts SALES_OUT movements to inventory.
func (uc *SalesUsecase) Confirm(ctx context.Context, id, userID string) (*SalesDetailView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		sale, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if sale.Status != domain.SalesStatusDraft {
			return domain.ErrInvalidSalesState
		}
		items, err := uc.repo.GetItemsBySalesID(txCtx, id)
		if err != nil {
			return err
		}
		return uc.confirmSalesTx(txCtx, sale, items, userID)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// Cancel transitions a CONFIRMED sale to CANCELLED and posts SALES_VOID to inventory.
func (uc *SalesUsecase) Cancel(ctx context.Context, id, userID string, reason *string) (*SalesDetailView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		sale, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if sale.Status != domain.SalesStatusConfirmed {
			return domain.ErrInvalidSalesState
		}
		if sale.PaidAmount.Amount() > 0 {
			return domain.ErrCannotCancelWithPaid
		}

		items, err := uc.repo.GetItemsBySalesID(txCtx, id)
		if err != nil {
			return err
		}
		movements := toStockMovementItems(sale, items, userID)
		if err := uc.stockMutator.PostSalesVoid(txCtx, movements); err != nil {
			return err
		}

		now := time.Now()
		sale.Status = domain.SalesStatusCancelled
		sale.CancelledBy = &userID
		sale.CancelledAt = &now
		sale.CancellationReason = reason
		sale.UpdatedAt = now
		return uc.repo.UpdateStatus(txCtx, sale)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// RecordPayment records a customer receivable payment and updates PaidAmount, RemainingAmount, and PaymentStatus.
func (uc *SalesUsecase) RecordPayment(ctx context.Context, id, userID string, input RecordSalesPaymentInput) (*SalesDetailView, error) {
	if !input.PaymentMethod.IsValid() {
		return nil, domain.ErrInvalidPaymentMethod
	}
	if input.Amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		sale, err := uc.repo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if sale.Status != domain.SalesStatusConfirmed {
			return domain.ErrInvalidSalesState
		}
		if input.Amount > sale.RemainingAmount.Amount() {
			return domain.ErrPaymentExceedsBalance
		}

		payMoney, err := money.New(input.Amount, sale.TotalAmount.Currency())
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
			payNum := fmt.Sprintf("PAY-SLS-%s-%04d", now.Format("200601"), count+1+int64(attempt))
			payment := domain.NewSalesPayment(payNum, sale.ID, input.PaymentDate, payMoney, input.PaymentMethod, input.ReferenceNumber, input.Notes, userID)
			if err := uc.repo.CreatePayment(txCtx, payment); err != nil {
				if isDuplicateKeyErr(err, "uq_sales_payments_number") {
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

		newPaid, err := sale.PaidAmount.Add(payMoney)
		if err != nil {
			return err
		}
		sale.PaidAmount = newPaid
		sale.RecalculatePaymentStatus()
		sale.UpdatedAt = now
		return uc.repo.UpdateStatus(txCtx, sale)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

func (uc *SalesUsecase) confirmSalesTx(ctx context.Context, sale *domain.Sale, items []*domain.SalesItem, userID string) error {
	movements := toStockMovementItems(sale, items, userID)
	if err := uc.stockMutator.PostSalesOut(ctx, movements); err != nil {
		return err
	}
	now := time.Now()
	sale.Status = domain.SalesStatusConfirmed
	sale.ConfirmedBy = &userID
	sale.ConfirmedAt = &now
	sale.UpdatedAt = now
	return uc.repo.UpdateStatus(ctx, sale)
}

func buildSalesEntity(
	number string,
	customerID *string,
	customerName string,
	salesDate time.Time,
	dueDate *time.Time,
	headerDiscount int64,
	notes *string,
	createdBy string,
	itemInputs []SalesItemInput,
) (*domain.Sale, []*domain.SalesItem, error) {
	if len(itemInputs) == 0 {
		return nil, nil, domain.ErrEmptySalesItems
	}
	if headerDiscount < 0 {
		return nil, nil, domain.ErrInvalidAmount
	}

	items := make([]*domain.SalesItem, 0, len(itemInputs))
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

		items = append(items, domain.NewSalesItem("", in.MaterialID, in.UoMID, in.Qty, money.IDR(in.UnitPrice), money.IDR(in.DiscountAmount), money.IDR(lineSub), in.Notes))
	}

	if headerDiscount > subtotalSum {
		return nil, nil, domain.ErrDiscountExceedsTotal
	}
	totalAmt := subtotalSum - headerDiscount

	sale := domain.NewSale(
		number,
		customerID,
		customerName,
		salesDate,
		dueDate,
		money.IDR(subtotalSum),
		money.IDR(headerDiscount),
		money.IDR(totalAmt),
		notes,
		createdBy,
	)
	for _, item := range items {
		item.SalesID = sale.ID
	}
	return sale, items, nil
}

func (uc *SalesUsecase) resolveCustomer(ctx context.Context, customerID, customerName *string) (*string, string, error) {
	if customerID != nil && strings.TrimSpace(*customerID) != "" {
		id := strings.TrimSpace(*customerID)
		cust, err := uc.customerReader.GetCustomerByID(ctx, id)
		if err != nil {
			return nil, "", err
		}
		if cust == nil {
			return nil, "", domain.ErrCustomerNotFound
		}
		if !cust.IsActive {
			return nil, "", domain.ErrCustomerInactive
		}
		return &id, cust.Name, nil
	}
	if customerName != nil && strings.TrimSpace(*customerName) != "" {
		return nil, strings.TrimSpace(*customerName), nil
	}
	return nil, "", domain.ErrCustomerRequired
}

func (uc *SalesUsecase) validateItemsExist(ctx context.Context, items []SalesItemInput) error {
	if len(items) == 0 {
		return domain.ErrEmptySalesItems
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

func (uc *SalesUsecase) fetchMaterialMap(ctx context.Context, ids []string) (map[string]*domain.MaterialSummary, error) {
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

func (uc *SalesUsecase) fetchUoMMap(ctx context.Context, ids []string) (map[string]*domain.UoMSummary, error) {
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

func toSummaryView(s *domain.Sale) SalesSummaryView {
	return SalesSummaryView{
		ID:                 s.ID,
		SalesNumber:        s.SalesNumber,
		CustomerID:         s.CustomerID,
		CustomerName:       s.CustomerName,
		SalesDate:          s.SalesDate,
		DueDate:            s.DueDate,
		SubtotalAmount:     s.SubtotalAmount,
		DiscountAmount:     s.DiscountAmount,
		TotalAmount:        s.TotalAmount,
		PaidAmount:         s.PaidAmount,
		RemainingAmount:    s.RemainingAmount,
		Status:             s.Status,
		PaymentStatus:      s.PaymentStatus,
		Notes:              s.Notes,
		CreatedBy:          s.CreatedBy,
		ConfirmedBy:        s.ConfirmedBy,
		ConfirmedAt:        s.ConfirmedAt,
		CancelledBy:        s.CancelledBy,
		CancelledAt:        s.CancelledAt,
		CancellationReason: s.CancellationReason,
		CreatedAt:          s.CreatedAt,
		UpdatedAt:          s.UpdatedAt,
	}
}

func toStockMovementItems(s *domain.Sale, items []*domain.SalesItem, userID string) []domain.StockMovementItem {
	out := make([]domain.StockMovementItem, len(items))
	for i, item := range items {
		out[i] = domain.StockMovementItem{
			MaterialID:      item.MaterialID,
			UoMID:           item.UoMID,
			Qty:             item.Qty,
			ReferenceID:     s.ID,
			ReferenceNumber: s.SalesNumber,
			Notes:           s.Notes,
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

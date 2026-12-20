package usecase_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/material/usecase"
	uomdomain "github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type mockProductRepo struct {
	items map[string]*domain.Product
}

func newMockProductRepo() *mockProductRepo {
	return &mockProductRepo{items: make(map[string]*domain.Product)}
}

func (m *mockProductRepo) GetByID(_ context.Context, id string) (*domain.Product, error) {
	p, ok := m.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	return p, nil
}

func (m *mockProductRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Product, error) {
	res := make([]*domain.Product, 0, len(ids))
	for _, id := range ids {
		if p, ok := m.items[id]; ok {
			res = append(res, p)
		}
	}
	return res, nil
}

func (m *mockProductRepo) GetByCode(_ context.Context, code string) (*domain.Product, error) {
	norm := domain.NormalizeCode(code)
	for _, p := range m.items {
		if p.Code != nil && *p.Code == norm {
			return p, nil
		}
	}
	return nil, domain.ErrProductNotFound
}

func (m *mockProductRepo) List(_ context.Context, _ domain.ProductFilter, _ response.PaginationParams) ([]*domain.Product, int64, error) {
	res := make([]*domain.Product, 0, len(m.items))
	for _, p := range m.items {
		res = append(res, p)
	}
	return res, int64(len(res)), nil
}

func (m *mockProductRepo) GetLookup(_ context.Context, _ domain.ProductLookupFilter, _ response.PaginationParams) ([]*domain.ProductLookup, int64, error) {
	return nil, 0, nil
}

func (m *mockProductRepo) Create(_ context.Context, p *domain.Product) error {
	m.items[p.ID] = p
	return nil
}

func (m *mockProductRepo) Update(_ context.Context, p *domain.Product) error {
	m.items[p.ID] = p
	return nil
}

func (m *mockProductRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}

type mockMaterialRepo struct {
	items map[string]*domain.Material
}

func newMockMaterialRepo() *mockMaterialRepo {
	return &mockMaterialRepo{items: make(map[string]*domain.Material)}
}

func (m *mockMaterialRepo) GetByID(_ context.Context, id string) (*domain.Material, error) {
	mat, ok := m.items[id]
	if !ok {
		return nil, domain.ErrMaterialNotFound
	}
	return mat, nil
}

func (m *mockMaterialRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Material, error) {
	res := make([]*domain.Material, 0, len(ids))
	for _, id := range ids {
		if mat, ok := m.items[id]; ok {
			res = append(res, mat)
		}
	}
	return res, nil
}

func (m *mockMaterialRepo) GetBySKU(_ context.Context, sku string) (*domain.Material, error) {
	norm := domain.NormalizeCode(sku)
	for _, mat := range m.items {
		if mat.SKU == norm {
			return mat, nil
		}
	}
	return nil, domain.ErrMaterialNotFound
}

func (m *mockMaterialRepo) GetByProductID(_ context.Context, productID string) ([]*domain.Material, error) {
	var res []*domain.Material
	for _, mat := range m.items {
		if mat.ProductID == productID {
			res = append(res, mat)
		}
	}
	return res, nil
}

func (m *mockMaterialRepo) HasByProductID(_ context.Context, productID string) (bool, error) {
	for _, mat := range m.items {
		if mat.ProductID == productID {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockMaterialRepo) List(_ context.Context, _ domain.MaterialFilter, _ response.PaginationParams) ([]*domain.Material, int64, error) {
	return nil, 0, nil
}

func (m *mockMaterialRepo) SearchIDs(_ context.Context, _ domain.MaterialFilter) ([]string, error) {
	return nil, nil
}

func (m *mockMaterialRepo) GetLookup(_ context.Context, _ domain.MaterialLookupFilter, _ response.PaginationParams) ([]*domain.Material, int64, error) {
	return nil, 0, nil
}

func (m *mockMaterialRepo) Create(_ context.Context, mat *domain.Material) error {
	m.items[mat.ID] = mat
	return nil
}

func (m *mockMaterialRepo) Update(_ context.Context, mat *domain.Material) error {
	m.items[mat.ID] = mat
	return nil
}

func (m *mockMaterialRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}

type mockConversionRepo struct {
	items map[string][]*domain.MaterialUoMConversion
}

func newMockConversionRepo() *mockConversionRepo {
	return &mockConversionRepo{items: make(map[string][]*domain.MaterialUoMConversion)}
}

func (m *mockConversionRepo) GetByMaterialID(_ context.Context, materialID string) ([]*domain.MaterialUoMConversion, error) {
	return m.items[materialID], nil
}

func (m *mockConversionRepo) GetByMaterialIDs(_ context.Context, materialIDs []string) ([]*domain.MaterialUoMConversion, error) {
	var res []*domain.MaterialUoMConversion
	for _, id := range materialIDs {
		res = append(res, m.items[id]...)
	}
	return res, nil
}

func (m *mockConversionRepo) ReplaceForMaterial(_ context.Context, materialID string, conversions []*domain.MaterialUoMConversion) error {
	m.items[materialID] = conversions
	return nil
}

func (m *mockConversionRepo) IsUoMInUse(_ context.Context, _ string) (bool, error) {
	return false, nil
}

type mockUoMRepoForMat struct {
	items map[string]*uomdomain.UoM
}

func (m *mockUoMRepoForMat) GetByID(_ context.Context, id string) (*uomdomain.UoM, error) {
	u, ok := m.items[id]
	if !ok {
		return nil, uomdomain.ErrUoMNotFound
	}
	return u, nil
}

func (m *mockUoMRepoForMat) GetByIDs(_ context.Context, ids []string) ([]*uomdomain.UoM, error) {
	res := make([]*uomdomain.UoM, 0, len(ids))
	for _, id := range ids {
		if u, ok := m.items[id]; ok {
			res = append(res, u)
		}
	}
	return res, nil
}

func (m *mockUoMRepoForMat) GetByCode(_ context.Context, _ string) (*uomdomain.UoM, error) {
	return nil, uomdomain.ErrUoMNotFound
}
func (m *mockUoMRepoForMat) List(_ context.Context, _ uomdomain.UoMFilter, _ response.PaginationParams) ([]*uomdomain.UoM, int64, error) {
	return nil, 0, nil
}
func (m *mockUoMRepoForMat) GetLookup(_ context.Context, _ uomdomain.UoMLookupFilter, _ response.PaginationParams) ([]*uomdomain.UoMLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockUoMRepoForMat) Create(_ context.Context, _ *uomdomain.UoM) error { return nil }
func (m *mockUoMRepoForMat) Update(_ context.Context, _ *uomdomain.UoM) error { return nil }
func (m *mockUoMRepoForMat) Delete(_ context.Context, _ string) error         { return nil }

type mockTxChecker struct {
	hasTx bool
}

func (c *mockTxChecker) HasMaterialTransactions(_ context.Context, _ string) (bool, error) {
	return c.hasTx, nil
}

func TestProductAndMaterialUsecase_CreateAndProtectBaseUoM(t *testing.T) {
	catRepo := newMockCategoryRepo()
	brandRepo := newMockBrandRepo()
	prodRepo := newMockProductRepo()
	matRepo := newMockMaterialRepo()
	convRepo := newMockConversionRepo()

	rollUoM := uomdomain.NewUoM("ROLL", "Roll", nil, false)
	dusUoM := uomdomain.NewUoM("DUS", "Dus", nil, false)
	uomRepo := &mockUoMRepoForMat{
		items: map[string]*uomdomain.UoM{
			rollUoM.ID: rollUoM,
			dusUoM.ID:  dusUoM,
		},
	}

	cat := domain.NewCategory(nil, "STICKER", "Sticker Vinyl", nil)
	require.NoError(t, catRepo.Create(context.Background(), cat))
	brand := domain.NewBrand("RITRAMA", "Ritrama", nil)
	require.NoError(t, brandRepo.Create(context.Background(), brand))

	matUC := usecase.NewMaterialUsecase(matRepo, convRepo, prodRepo, uomRepo, nil, zap.NewNop())
	prodUC := usecase.NewProductUsecase(prodRepo, catRepo, brandRepo, matRepo, matUC, nil, zap.NewNop())

	w := decimal.NewFromInt(127)
	l := decimal.NewFromInt(50)
	detail, err := prodUC.Create(context.Background(), usecase.CreateProductInput{
		Name:         "Sticker Vinyl Ritrama",
		CategoryID:   cat.ID,
		BrandID:      &brand.ID,
		MaterialType: domain.MaterialTypeRoll,
		Variants: []usecase.CreateMaterialVariantInput{
			{
				SKU:           "stk-rit-127g",
				VariantName:   "127cm x 50m Glossy",
				BaseUoMID:     rollUoM.ID,
				BaseSellPrice: 1200000,
				MinStock:      "5",
				Specs:         domain.MaterialSpecs{WidthCM: &w, LengthM: &l},
				Conversions: []usecase.ConversionInput{
					{UoMID: dusUoM.ID, ConversionFactor: "10", IsDefaultPurchase: true},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, detail.Variants, 1)
	matID := detail.Variants[0].Material.ID
	assert.Equal(t, "STK-RIT-127G", detail.Variants[0].Material.SKU)
	require.Len(t, detail.Variants[0].Conversions, 1)

	// Reject decimal conversion factor when uom.allow_decimal is false
	_, err = matUC.ReplaceConversions(context.Background(), matID, []usecase.ConversionInput{
		{UoMID: dusUoM.ID, ConversionFactor: "10.5"},
	})
	assert.ErrorIs(t, err, domain.ErrDecimalNotAllowed)

	// Lock base_uom_id once material has transactions
	matUC.SetTransactionChecker(&mockTxChecker{hasTx: true})
	_, err = matUC.Update(context.Background(), matID, usecase.UpdateMaterialInput{
		SKU:           "STK-RIT-127G",
		VariantName:   "127cm x 50m Glossy",
		BaseUoMID:     dusUoM.ID,
		BaseSellPrice: 1200000,
		MinStock:      "5",
	})
	assert.ErrorIs(t, err, domain.ErrBaseUoMLocked)
}

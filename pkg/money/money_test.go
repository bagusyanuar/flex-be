package money_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/money"
)

func TestMoney_ArithmeticAndFormatting(t *testing.T) {
	price := money.IDR(50000)
	assert.Equal(t, int64(50000), price.Amount())
	assert.Equal(t, "IDR", price.Currency())
	assert.Equal(t, "Rp 50.000", price.FormatIDR())

	tax := price.Percentage(11.0)
	assert.Equal(t, int64(5500), tax.Amount())

	total, err := price.Add(tax)
	assert.NoError(t, err)
	assert.Equal(t, int64(55500), total.Amount())
	assert.Equal(t, "Rp 55.500", total.FormatIDR())

	sub := price.Multiply(3)
	assert.Equal(t, int64(150000), sub.Amount())

	_, err = money.New(-100, "IDR")
	assert.ErrorIs(t, err, money.ErrNegativeAmount)

	usd := money.MustNew(100, "USD")
	_, err = price.Add(usd)
	assert.ErrorIs(t, err, money.ErrCurrencyMismatch)
}

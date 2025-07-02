package repository

import (
	"context"
	"database/sql"
	"orders/internal/models"
	"time"

	"orders/internal/repository/mocks"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestRepo(t *testing.T) {
	logger := zap.NewNop()
	ctrl := gomock.NewController(t)
	iquery := mocks.NewMockIQuery(ctrl)
	txRepo := mocks.NewMockTxRepository(ctrl)

	txRepo.EXPECT().GetDb(gomock.Any()).Return(iquery)

	iquery.EXPECT().
		QueryRow(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, query string, args ...any) *mocks.FakeRow {
			t.Logf("SQL: %s\nArgs: %v", query, args)
			return &mocks.FakeRow{}
		})

	repo := NewOrderRepository(txRepo, logger)
	_, err := repo.Update(context.Background(), &models.Order{}, "123")
	assert.NoError(t, err)

}
func TestTotalChecker(t *testing.T) {
	type check struct {
		Price    int
		Quantity int
		Discount int
		Exp      int
	}
	vals := []*check{
		{
			Price:    10,
			Quantity: 10,
			Discount: 0,
			Exp:      100,
		},
		{
			Price:    10,
			Quantity: 10,
			Discount: 25,
			Exp:      75,
		},
	}
	for _, val := range vals {
		n := totalChecker(&models.OrderItem{Quantity: val.Quantity, Unit_price: int64(val.Price),
			Discount_ratio: int64(val.Discount)}, &models.OrderItem{})
		if n != int64(val.Exp) {
			t.Errorf("Val is %d ,but Exepted val :%d ", n, val.Exp)
		}

		n = totalChecker(&models.OrderItem{}, &models.OrderItem{Quantity: val.Quantity, Unit_price: int64(val.Price),
			Discount_ratio: int64(val.Discount)})
		if n != int64(val.Exp) {
			t.Errorf("Val is %d ,but Exepted val :%d ", n, val.Exp)
		}
	}

}
func TestWrappers(t *testing.T) {
	currT := time.Now()
	checkTime := sqlUnWrapTime(sql.NullTime{
		Time:  currT,
		Valid: true,
	})
	if !currT.Equal(*checkTime) {
		t.Errorf("return time %v exepted %v", checkTime, currT)
	}
	checkTime = sqlUnWrapTime(sql.NullTime{
		Time:  currT,
		Valid: false,
	})
	if checkTime != nil {
		t.Errorf("return time %v exepted nil", checkTime)
	}

	checkInt := sqlUnwrapINT64(sql.NullInt64{
		Int64: 25,
		Valid: true,
	})
	if checkInt != 25 {
		t.Errorf("return val %d exepted %d", checkInt, 25)
	}
	checkInt = sqlUnwrapINT64(sql.NullInt64{
		Int64: 25,
		Valid: false,
	})
	if checkInt != 0 {
		t.Errorf("return val %d exepted %d", checkInt, 0)
	}
}

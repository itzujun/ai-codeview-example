package logic

import (
	"context"
	"testing"

	"github.com/itzujun/ai-codeview-example/internal/config"
	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"
)

func TestNormalRequests(t *testing.T) {
	ctx := context.Background()
	sc := svc.NewServiceContext(config.Config{})

	if r, err := NewGetAddressLogic(ctx, sc).GetAddress(&types.UserReq{Id: 1}); err != nil || r.City != "Singapore" {
		t.Errorf("GetAddress = %+v, %v", r, err)
	}
	if r, err := NewAddCartLogic(ctx, sc).AddCart(&types.AddCartReq{UserId: 1, Sku: "sku-1", Count: 2}); err != nil || r.Count != 2 {
		t.Errorf("AddCart = %+v, %v", r, err)
	}
	if r, err := NewGetFirstItemLogic(ctx, sc).GetFirstItem(&types.OrderReq{Id: 1}); err != nil || r.Sku != "sku-1" {
		t.Errorf("GetFirstItem = %+v, %v", r, err)
	}
	if r, err := NewCancelOrderLogic(ctx, sc).CancelOrder(&types.OrderReq{Id: 1}); err != nil || r.Status != "cancelled" {
		t.Errorf("CancelOrder = %+v, %v", r, err)
	}
	if r, err := NewRefundOrderLogic(ctx, sc).RefundOrder(&types.RefundReq{Id: 1, Amount: 300}); err != nil || r.PerInstallment != 100 {
		t.Errorf("RefundOrder = %+v, %v", r, err)
	}
	if r, err := NewGetSettingLogic(ctx, sc).GetSetting(&types.SettingReq{Key: "currency"}); err != nil || r.Value != "SGD" {
		t.Errorf("GetSetting = %+v, %v", r, err)
	}
	if _, err := NewGetAddressLogic(ctx, sc).GetAddress(&types.UserReq{Id: 99}); err != svc.ErrUserNotFound {
		t.Errorf("unknown user error = %v", err)
	}
}

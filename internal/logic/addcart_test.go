package logic

import (
	"context"
	"testing"

	"github.com/itzujun/ai-codeview-example/internal/config"
	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"
)

func TestAddCart_NilCart(t *testing.T) {
	ctx := context.Background()
	sc := svc.NewServiceContext(config.Config{})

	r, err := NewAddCartLogic(ctx, sc).AddCart(&types.AddCartReq{UserId: 2, Sku: "sku-1", Count: 1})
	if err != nil {
		t.Fatalf("AddCart = %v, want nil error", err)
	}
	if r.Count != 1 {
		t.Errorf("AddCart count = %d, want 1", r.Count)
	}
}

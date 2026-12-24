package logic

import (
	"context"
	"testing"

	"github.com/itzujun/ai-codeview-example/internal/config"
	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"
)

func TestGetAddress_NilAddress(t *testing.T) {
	ctx := context.Background()
	sc := svc.NewServiceContext(config.Config{})

	r, err := NewGetAddressLogic(ctx, sc).GetAddress(&types.UserReq{Id: 2})
	if err == nil {
		t.Fatalf("GetAddress(2) = %+v, nil error, want error", r)
	}
	if r != nil {
		t.Errorf("GetAddress(2) response = %+v, want nil", r)
	}
}

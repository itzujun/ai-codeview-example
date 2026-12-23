// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddCartLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddCartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCartLogic {
	return &AddCartLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddCartLogic) AddCart(req *types.AddCartReq) (resp *types.AddCartResp, err error) {
	store := l.svcCtx.Store
	store.Mu.Lock()
	defer store.Mu.Unlock()

	user, ok := store.Users[req.UserId]
	if !ok {
		return nil, svc.ErrUserNotFound
	}

	if user.Cart == nil {
		user.Cart = make(map[string]int)
	}
	user.Cart[req.Sku] += req.Count

	return &types.AddCartResp{Count: user.Cart[req.Sku]}, nil
}

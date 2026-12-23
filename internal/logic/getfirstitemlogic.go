// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFirstItemLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFirstItemLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFirstItemLogic {
	return &GetFirstItemLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFirstItemLogic) GetFirstItem(req *types.OrderReq) (resp *types.FirstItemResp, err error) {
	order, ok := l.svcCtx.Store.Orders[req.Id]
	if !ok {
		return nil, svc.ErrOrderNotFound
	}

	return &types.FirstItemResp{Sku: order.Items[0]}, nil
}

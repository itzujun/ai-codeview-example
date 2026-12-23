// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RefundOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefundOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefundOrderLogic {
	return &RefundOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RefundOrderLogic) RefundOrder(req *types.RefundReq) (resp *types.RefundResp, err error) {
	order, ok := l.svcCtx.Store.Orders[req.Id]
	if !ok {
		return nil, svc.ErrOrderNotFound
	}

	return &types.RefundResp{PerInstallment: req.Amount / order.Installments}, nil
}

// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAddressLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAddressLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAddressLogic {
	return &GetAddressLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetAddressLogic) GetAddress(req *types.UserReq) (resp *types.AddressResp, err error) {
	user, ok := l.svcCtx.Store.Users[req.Id]
	if !ok {
		return nil, svc.ErrUserNotFound
	}
	if user.Address == nil {
		return nil, svc.ErrAddressNotFound
	}

	return &types.AddressResp{
		Name: user.Name,
		City: user.Address.City,
	}, nil
}

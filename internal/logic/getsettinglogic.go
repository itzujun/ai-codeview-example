// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSettingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetSettingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSettingLogic {
	return &GetSettingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetSettingLogic) GetSetting(req *types.SettingReq) (resp *types.SettingResp, err error) {
	value, ok := l.svcCtx.Store.Settings[req.Key]
	if !ok {
		return nil, svc.ErrSettingNotFound
	}

	return &types.SettingResp{Value: value.(string)}, nil
}

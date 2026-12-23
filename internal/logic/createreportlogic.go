// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateReportLogic {
	return &CreateReportLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateReportLogic) CreateReport(req *types.ReportReq) (resp *types.ReportResp, err error) {
	go l.buildReport(req.Day)

	return &types.ReportResp{Status: "accepted"}, nil
}

func (l *CreateReportLogic) buildReport(day string) {
	sales := l.svcCtx.Store.Sales[day]

	var total int64
	for _, amount := range sales {
		total += amount
	}

	l.Infof("report %s: total=%d average=%d", day, total, total/int64(len(sales)))
}

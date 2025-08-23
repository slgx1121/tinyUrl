package logic

import (
	"context"
	"database/sql"
	"errors"

	"tinyUrl/internal/svc"
	"tinyUrl/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShowLogic {
	return &ShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ShowLogic) Show(req *types.ShowRequest) (resp *types.ShowResponse, err error) {
	// todo: add your logic here and delete this line
	u, err := l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{String: req.ShortURL, Valid: true})
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("Not Found")
		}
		logx.Error("FindOneBySurl err: %v", err)
		return nil, err
	}
	resp = &types.ShowResponse{
		LongURL: u.Lurl.String,
	}
	return resp, nil
}

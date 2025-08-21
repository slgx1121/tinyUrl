package logic

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"tinyUrl/model"

	"tinyUrl/internal/svc"
	"tinyUrl/internal/types"
	"tinyUrl/pkg"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ConvertLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConvertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConvertLogic {
	return &ConvertLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Convert 转换长链接为短链接
func (l *ConvertLogic) Convert(req *types.ConvertRequest) (resp *types.ConvertResponse, err error) {
	// 1. 校验输入的长链接
	//1.1 校验长链接是否为空
	if req.LongURL == "" {
		return nil, errors.New("长链接不能为空")
	}
	//1.2 长链接是否可访问
	if ok := pkg.GetAlive(req.LongURL); !ok {
		return nil, errors.New("长链接不可访问")
	}
	//1.3 长链接是否已经存在
	//1.3.1 给长链接生成md5值
	md5URL := pkg.SumMD5([]byte(req.LongURL))
	//1.3.2 根据md5值查数据库是否存在
	_, err = l.svcCtx.ShortUrlModel.FindOneByMd5(l.ctx, sql.NullString{String: md5URL, Valid: true})
	if err != sqlx.ErrNotFound {
		if err == nil {
			return nil, errors.New("长链接已存在")
		}
		logx.Error("FindOneByMd5 err:", err)
		return nil, err
	}
	//1.4 不能是短链接
	//1.4.1 获取短链字符串
	basePath, err := pkg.GetBasePath(req.LongURL)
	if err != nil {
		logx.Error("GetBasePath err:", err)
		return nil, err
	}
	//1.4.2 校验短链字符串是否存在
	_, err = l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{String: basePath, Valid: true})
	if err != sqlx.ErrNotFound {
		if err == nil {
			return nil, errors.New("短链接已存在")
		}
		logx.Error("FindOneByShortUrl err:", err)
		return nil, err
	}

	//2 取号 基于mysql自增id实现的发号器
	seq, err := l.svcCtx.Sequence.Next()
	if err != nil {
		logx.Error("Next err:", err)
		return nil, err
	}
	//3 转换成短链
	short := pkg.To62String(seq)
	fmt.Printf("short:%v\n", short)
	//3.1 黑名单 敏感词汇 避免特殊词
	if _, ok := l.svcCtx.ShortUrlBlackList[short]; ok {
		logx.Error("ShortUrlBlackList err")
		return nil, errors.New("敏感词汇")
	}
	// 4. 存储长短链接映射关系
	_, err = l.svcCtx.ShortUrlModel.Insert(l.ctx, &model.ShortUrlMap{
		Lurl: sql.NullString{String: req.LongURL, Valid: true},
		Md5:  sql.NullString{String: md5URL, Valid: true},
		Surl: sql.NullString{String: short, Valid: true},
	})
	if err != nil {
		logx.Error("Insert err:", err)
		return nil, err
	}
	// 5. 返回响应 短域名+短链接
	shortURL := l.svcCtx.ShortDomain + "/" + short
	resp = &types.ConvertResponse{
		ShortURL: shortURL,
	}
	return resp, nil
}

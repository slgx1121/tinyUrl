package svc

import (
	"tinyUrl/internal/config"
	"tinyUrl/model"
	"tinyUrl/sequence"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config            config.Config
	DB                sqlx.SqlConn
	ShortUrlModel     model.ShortUrlMapModel
	Sequence          *sequence.MysqlSequence
	ShortUrlBlackList map[string]struct{}
	ShortDomain       string
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 把配置文件中的黑名单加载到map，方便后续判断
	m := make(map[string]struct{}, len(c.BlackList))
	for _, v := range c.BlackList {
		m[v] = struct{}{}
	}
	//初始化redis
	//store, err := redis.NewRedis(c.CacheRedis[0].RedisConf, func(r *redis.Redis) {
	//	r.Type = redis.NodeType // 节点类型
	//})
	//if err != nil {
	//	logx.Error("Failed to initialize Redis: %v", err)
	//	panic(err)
	//}

	return &ServiceContext{
		Config:            c,
		DB:                sqlx.NewMysql(c.MySQL.DataSource),
		ShortUrlModel:     model.NewShortUrlMapModel(sqlx.NewMysql(c.MySQL.DataSource)),
		Sequence:          sequence.NewMysqlSequence(c.MySQL.DataSource),
		ShortUrlBlackList: m, // 短链接黑名单
		ShortDomain:       c.ShortDomain,
	}
}

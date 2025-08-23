package config

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	MySQL       sqlx.SqlConf
	BaseString  string // base62指定的基础字符串
	BlackList   []string
	ShortDomain string
	//CacheRedis  cache.CacheConf
}

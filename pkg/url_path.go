package pkg

import (
	"net/url"
	"path"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetBasePath 获取URL的基础路径
// 例如：https://www.baidu.com/s?ie=utf-8&wd=go-zero 返回 s
func GetBasePath(targetURL string) (string, error) {
	myURL, err := url.Parse(targetURL)
	if err != nil {
		logx.Error("Parse err:", err)
		return "", err
	}
	return path.Base(myURL.Path), nil
}

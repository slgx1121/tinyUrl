package pkg

import (
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// client全局客户端
var client = &http.Client{
	Transport: &http.Transport{
		DisableKeepAlives: true,
	},
	Timeout: time.Second * 5,
}

func GetAlive(url string) bool {
	resp, err := client.Get(url)
	if err != nil {
		logx.Error("GetAlive err:", err)
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

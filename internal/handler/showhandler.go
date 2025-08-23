package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tinyUrl/internal/logic"
	"tinyUrl/internal/svc"
	"tinyUrl/internal/types"
)

func ShowHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ShowRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewShowLogic(r.Context(), svcCtx)
		resp, err := l.Show(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			//httpx.OkJsonCtx(r.Context(), w, resp)
			//重定向
			http.Redirect(w, r, resp.LongURL, http.StatusFound)
		}
	}
}

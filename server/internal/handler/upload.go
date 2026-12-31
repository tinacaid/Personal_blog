package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Upload 管理端文件上传：multipart/form-data，字段 file，可选 dir（avatar/banner/areas/updates/life/posts/music/misc）
func (a *App) Upload(c *gin.Context) {
	if a.OSS == nil {
		fail(c, http.StatusServiceUnavailable, "OSS 未配置或初始化失败，请检查 .env 中的 OSS 配置")
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "缺少文件字段 file")
		return
	}
	dir := c.DefaultPostForm("dir", "misc")
	result, err := a.OSS.Upload(c.Request.Context(), dir, file)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, result)
}

package handler

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"personal-blog/server/internal/model"
)

type guestbookInput struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

func (a *App) ListGuestbook(c *gin.Context) {
	page, pageSize := pagination(c)
	query := a.DB.Model(&model.GuestbookMessage{}).Where("status = ?", "approved")
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取留言失败")
		return
	}
	var notes []model.GuestbookMessage
	if err := query.Order("created_at desc, id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&notes).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取留言失败")
		return
	}
	for i := range notes {
		notes[i].Date = formatGuestbookDate(notes[i].CreatedAt)
	}
	if notes == nil {
		notes = []model.GuestbookMessage{}
	}
	ok(c, gin.H{"list": notes, "total": total, "page": page, "pageSize": pageSize})
}

func (a *App) CreateGuestbook(c *gin.Context) {
	var input guestbookInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Message = strings.TrimSpace(input.Message)
	if n := utf8.RuneCountInString(input.Name); n < 1 || n > 30 {
		fail(c, http.StatusBadRequest, "昵称长度需在 1~30 个字符之间")
		return
	}
	if n := utf8.RuneCountInString(input.Message); n < 1 || n > 500 {
		fail(c, http.StatusBadRequest, "留言内容需在 1~500 个字符之间")
		return
	}

	ip := c.ClientIP()
	if a.Redis != nil {
		key := "guestbook:limit:" + ip
		allowed, err := a.Redis.SetNX(c.Request.Context(), key, 1, 30*time.Second).Result()
		if err == nil && !allowed {
			fail(c, http.StatusTooManyRequests, "留言太频繁，请稍后再试")
			return
		}
	}

	note := model.GuestbookMessage{
		Name:    input.Name,
		Content: input.Message,
		Status:  "approved",
		IP:      ip,
	}
	if err := a.DB.Create(&note).Error; err != nil {
		fail(c, http.StatusInternalServerError, "保存留言失败")
		return
	}
	note.Date = formatGuestbookDate(note.CreatedAt)
	created(c, note)
}

func (a *App) AdminListGuestbook(c *gin.Context) {
	page, pageSize := pagination(c)
	query := a.DB.Model(&model.GuestbookMessage{})
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取留言失败")
		return
	}
	var notes []model.GuestbookMessage
	if err := query.Order("created_at desc, id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&notes).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取留言失败")
		return
	}
	for i := range notes {
		notes[i].Date = formatGuestbookDate(notes[i].CreatedAt)
	}
	if notes == nil {
		notes = []model.GuestbookMessage{}
	}
	ok(c, gin.H{"list": notes, "total": total, "page": page, "pageSize": pageSize})
}

func (a *App) UpdateGuestbookStatus(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var input struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "缺少 status")
		return
	}
	if input.Status != "approved" && input.Status != "pending" && input.Status != "rejected" {
		fail(c, http.StatusBadRequest, "status 只能是 approved / pending / rejected")
		return
	}
	result := a.DB.Model(&model.GuestbookMessage{}).Where("id = ?", id).Update("status", input.Status)
	if result.Error != nil {
		fail(c, http.StatusInternalServerError, "更新留言状态失败")
		return
	}
	if result.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "留言不存在")
		return
	}
	ok(c, gin.H{"id": id, "status": input.Status})
}

func (a *App) DeleteGuestbook(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	result := a.DB.Delete(&model.GuestbookMessage{}, id)
	if result.Error != nil {
		fail(c, http.StatusInternalServerError, "删除留言失败")
		return
	}
	if result.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "留言不存在")
		return
	}
	ok(c, gin.H{"id": id})
}

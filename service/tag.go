package service

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/keainya/service_temp/object"
)

type createTagRequest struct {
	Name  string `json:"name" binding:"required"`
	Color string `json:"color"`
}

type updateTagRequest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type tagWithCount struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	NoteCount int64  `json:"note_count"`
	CreatedAt string `json:"created_at"`
}

// TagList GET /api/tags
func TagList(c *gin.Context) {
	userID := c.GetString("user_id")
	withCount := c.Query("with_count") == "true"

	var tags []object.Tag
	object.Database.Where("user_id = ?", userID).Order("name ASC").Find(&tags)

	if withCount {
		result := make([]tagWithCount, len(tags))
		for i, t := range tags {
			var count int64
			object.Database.Raw(
				`SELECT COUNT(*) FROM note_tags nt
				 JOIN notes n ON n.id = nt.note_id
				 WHERE nt.tag_id = ? AND n.user_id = ? AND n.deleted_at IS NULL`,
				t.ID, userID,
			).Scan(&count)

			result[i] = tagWithCount{
				ID:        t.ID,
				Name:      t.Name,
				Color:     t.Color,
				NoteCount: count,
				CreatedAt: t.CreatedAt.Format("2006-01-02T15:04:05Z"),
			}
		}
		c.JSON(http.StatusOK, Response{Code: 0, Msg: "ok", Data: result})
		return
	}

	items := make([]gin.H, len(tags))
	for i, t := range tags {
		items[i] = gin.H{
			"id":         t.ID,
			"name":       t.Name,
			"color":      t.Color,
			"created_at": t.CreatedAt,
		}
	}
	c.JSON(http.StatusOK, Response{Code: 0, Msg: "ok", Data: items})
}

// TagCreate POST /api/tags
func TagCreate(c *gin.Context) {
	userID := c.GetString("user_id")

	var req createTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Code: 1002, Msg: "参数校验失败"})
		return
	}

	if len(req.Name) < 1 || len(req.Name) > 50 {
		c.JSON(http.StatusBadRequest, Response{Code: 1002, Msg: "标签名需 1-50 字符"})
		return
	}

	color := req.Color
	if color == "" {
		color = "#3B82F6"
	}

	// 检查重复
	var exist object.Tag
	if err := object.Database.Where("user_id = ? AND name = ?", userID, req.Name).First(&exist).Error; err == nil {
		c.JSON(http.StatusBadRequest, Response{Code: 1001, Msg: "标签名已存在"})
		return
	}

	tag := object.Tag{
		ID:     uuid.New().String(),
		UserID: userID,
		Name:   req.Name,
		Color:  color,
	}

	if err := object.Database.Create(&tag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, Response{Code: 9000, Msg: "创建失败"})
		return
	}

	c.JSON(http.StatusCreated, Response{Code: 0, Msg: "创建成功", Data: gin.H{
		"id":         tag.ID,
		"name":       tag.Name,
		"color":      tag.Color,
		"created_at": tag.CreatedAt,
	}})
}

// TagUpdate PUT /api/tags/:id
func TagUpdate(c *gin.Context) {
	userID := c.GetString("user_id")
	tagID := c.Param("id")

	var req updateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Code: 1002, Msg: "参数校验失败"})
		return
	}

	db := object.Database
	var tag object.Tag
	if err := db.Where("id = ? AND user_id = ?", tagID, userID).First(&tag).Error; err != nil {
		c.JSON(http.StatusNotFound, Response{Code: 1004, Msg: "标签不存在"})
		return
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		if len(req.Name) > 50 {
			c.JSON(http.StatusBadRequest, Response{Code: 1002, Msg: "标签名需 1-50 字符"})
			return
		}
		// 检查重名（排除自己）
		var dup object.Tag
		if err := db.Where("user_id = ? AND name = ? AND id != ?", userID, req.Name, tagID).First(&dup).Error; err == nil {
			c.JSON(http.StatusBadRequest, Response{Code: 1001, Msg: "标签名已存在"})
			return
		}
		updates["name"] = req.Name
	}
	if req.Color != "" {
		updates["color"] = req.Color
	}

	if len(updates) > 0 {
		db.Model(&tag).Updates(updates)
	}

	// 重新查询
	db.First(&tag, "id = ?", tagID)

	c.JSON(http.StatusOK, Response{Code: 0, Msg: "更新成功", Data: gin.H{
		"id":         tag.ID,
		"name":       tag.Name,
		"color":      tag.Color,
		"created_at": tag.CreatedAt,
	}})
}

// TagDelete DELETE /api/tags/:id
func TagDelete(c *gin.Context) {
	userID := c.GetString("user_id")
	tagID := c.Param("id")

	db := object.Database
	var tag object.Tag
	if err := db.Where("id = ? AND user_id = ?", tagID, userID).First(&tag).Error; err != nil {
		c.JSON(http.StatusNotFound, Response{Code: 1004, Msg: "标签不存在"})
		return
	}

	// 解除关联
	db.Exec("DELETE FROM note_tags WHERE tag_id = ?", tagID)
	// 删除标签
	db.Delete(&tag)

	c.JSON(http.StatusOK, Response{Code: 0, Msg: "已删除"})
}

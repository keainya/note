package service

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/keainya/service_temp/object"
	"gorm.io/gorm"
)

type createNoteRequest struct {
	Title   string   `json:"title" binding:"required"`
	Content string   `json:"content"`
	TagIDs  []string `json:"tag_ids"`
}

type updateNoteRequest struct {
	Title   string   `json:"title" binding:"required"`
	Content string   `json:"content"`
	TagIDs  []string `json:"tag_ids"`
}

// NoteList GET /api/notes —— 笔记列表（分页、搜索、标签筛选）
func NoteList(c *gin.Context) {
	userID := c.GetString("user_id")
	db := object.Database

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	tagID := c.Query("tag_id")
	keyword := c.Query("keyword")
	trash, _ := strconv.ParseBool(c.DefaultQuery("trash", "false"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := db.Model(&object.Note{}).Where("user_id = ?", userID)

	if trash {
		query = query.Where("deleted_at IS NOT NULL")
	} else {
		query = query.Where("deleted_at IS NULL")
	}

	if tagID != "" {
		query = query.Joins("JOIN note_tags ON note_tags.note_id = notes.id").
			Where("note_tags.tag_id = ?", tagID)
	}

	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("(title LIKE ? OR content LIKE ?)", like, like)
	}

	var total int64
	query.Count(&total)

	var notes []object.Note
	query.Preload("Tags").
		Order("updated_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&notes)

	items := make([]gin.H, len(notes))
	for i, n := range notes {
		items[i] = noteToSummary(n)
	}

	c.JSON(http.StatusOK, Response{Code: 0, Msg: "ok", Data: gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}})
}

// NoteCreate POST /api/notes
func NoteCreate(c *gin.Context) {
	userID := c.GetString("user_id")

	var req createNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Code: 1002, Msg: "参数校验失败: " + err.Error()})
		return
	}

	if len(req.Title) < 1 || len(req.Title) > 200 {
		c.JSON(http.StatusBadRequest, Response{Code: 1002, Msg: "标题需 1-200 字符"})
		return
	}

	note := object.Note{
		ID:      uuid.New().String(),
		UserID:  userID,
		Title:   req.Title,
		Content: req.Content,
	}

	db := object.Database
	if err := db.Create(&note).Error; err != nil {
		c.JSON(http.StatusInternalServerError, Response{Code: 9000, Msg: "创建失败"})
		return
	}

	// 关联标签
	if len(req.TagIDs) > 0 {
		updateNoteTags(db, userID, note.ID, req.TagIDs)
	}

	// 重新查询完整笔记
	db.Preload("Tags").First(&note, "id = ?", note.ID)

	c.JSON(http.StatusCreated, Response{Code: 0, Msg: "创建成功", Data: noteToDetail(note)})
}

// NoteDetail GET /api/notes/:id
func NoteDetail(c *gin.Context) {
	userID := c.GetString("user_id")
	noteID := c.Param("id")

	var note object.Note
	if err := object.Database.Preload("Tags").
		Where("id = ? AND user_id = ?", noteID, userID).
		First(&note).Error; err != nil {
		c.JSON(http.StatusNotFound, Response{Code: 1004, Msg: "笔记不存在"})
		return
	}

	c.JSON(http.StatusOK, Response{Code: 0, Msg: "ok", Data: noteToDetail(note)})
}

// NoteUpdate PUT /api/notes/:id
func NoteUpdate(c *gin.Context) {
	userID := c.GetString("user_id")
	noteID := c.Param("id")

	var req updateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Code: 1002, Msg: "参数校验失败"})
		return
	}

	if len(req.Title) < 1 || len(req.Title) > 200 {
		c.JSON(http.StatusBadRequest, Response{Code: 1002, Msg: "标题需 1-200 字符"})
		return
	}

	db := object.Database
	var note object.Note
	if err := db.Where("id = ? AND user_id = ?", noteID, userID).First(&note).Error; err != nil {
		c.JSON(http.StatusNotFound, Response{Code: 1004, Msg: "笔记不存在"})
		return
	}

	note.Title = req.Title
	note.Content = req.Content
	db.Save(&note)

	// 更新标签关联
	updateNoteTags(db, userID, noteID, req.TagIDs)

	db.Preload("Tags").First(&note, "id = ?", noteID)

	c.JSON(http.StatusOK, Response{Code: 0, Msg: "更新成功", Data: noteToDetail(note)})
}

// NoteDelete DELETE /api/notes/:id —— 软删除
func NoteDelete(c *gin.Context) {
	userID := c.GetString("user_id")
	noteID := c.Param("id")

	result := object.Database.
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", noteID, userID).
		Delete(&object.Note{})

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, Response{Code: 1004, Msg: "笔记不存在"})
		return
	}

	c.JSON(http.StatusOK, Response{Code: 0, Msg: "已删除"})
}

// NoteRestore POST /api/notes/:id/restore
func NoteRestore(c *gin.Context) {
	userID := c.GetString("user_id")
	noteID := c.Param("id")

	var note object.Note
	db := object.Database
	if err := db.Unscoped().Where("id = ? AND user_id = ?", noteID, userID).First(&note).Error; err != nil {
		c.JSON(http.StatusNotFound, Response{Code: 1004, Msg: "笔记不存在"})
		return
	}
	if note.DeletedAt == nil {
		c.JSON(http.StatusBadRequest, Response{Code: -1, Msg: "笔记未被删除"})
		return
	}

	db.Unscoped().Model(&note).Update("deleted_at", nil)

	c.JSON(http.StatusOK, Response{Code: 0, Msg: "已恢复"})
}

// ---- 内部辅助 ----

func noteToSummary(n object.Note) gin.H {
	summary := n.Content
	if len(summary) > 100 {
		summary = summary[:100]
	}
	return gin.H{
		"id":         n.ID,
		"title":      n.Title,
		"summary":    summary,
		"tags":       tagsToSlice(n.Tags),
		"created_at": n.CreatedAt,
		"updated_at": n.UpdatedAt,
		"deleted_at": n.DeletedAt,
	}
}

func noteToDetail(n object.Note) gin.H {
	return gin.H{
		"id":         n.ID,
		"title":      n.Title,
		"content":    n.Content,
		"tags":       tagsToSlice(n.Tags),
		"created_at": n.CreatedAt,
		"updated_at": n.UpdatedAt,
		"deleted_at": n.DeletedAt,
	}
}

func tagsToSlice(tags []object.Tag) []gin.H {
	result := make([]gin.H, len(tags))
	for i, t := range tags {
		result[i] = gin.H{
			"id":    t.ID,
			"name":  t.Name,
			"color": t.Color,
		}
	}
	return result
}

func updateNoteTags(db *gorm.DB, userID, noteID string, tagIDs []string) {
	// 仅允许关联自己的标签
	var validTags []object.Tag
	db.Where("id IN ? AND user_id = ?", tagIDs, userID).Find(&validTags)

	var validIDs []string
	for _, t := range validTags {
		validIDs = append(validIDs, t.ID)
	}

	// 清除旧关联
	db.Exec("DELETE FROM note_tags WHERE note_id = ?", noteID)

	// 建立新关联
	for _, tid := range validIDs {
		db.Exec("INSERT OR IGNORE INTO note_tags (note_id, tag_id) VALUES (?, ?)", noteID, tid)
	}
}

package controller

import (
	"golang-task/task4/config"
	"golang-task/task4/model"
	"golang-task/task4/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentController struct{}

type CreateCommentRequest struct {
	Comment string `json:"comment" binding:"required,min=1,max=1000"`
}

func (cc *CommentController) CreateComment(c *gin.Context) {
	postId, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid post id")
		return
	}
	var createCommentsReq CreateCommentRequest
	if err := c.ShouldBind(&createCommentsReq); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	userId, exist := c.Get("userId")
	if !exist {
		utils.Unauthorized(c, "your not authenticated")
		return
	}
	var post model.Post
	if err := config.GetDB().Find(&post, postId).Error; err != nil {
		utils.InternalServerError(c, "post not found")
		return
	}

	comment := model.Comment{
		Content: createCommentsReq.Comment,
		UserId:  userId.(uint),
		PostId:  post.ID,
	}

	if err := config.GetDB().Create(&comment).Error; err != nil {
		utils.InternalServerError(c, "Failed to create comment")
		return
	}
	config.GetDB().Preload("User").First(&comment, comment.ID)
	utils.Success(c, comment)
}

func (cc *CommentController) GetComments(c *gin.Context) {
	postId, err := strconv.ParseUint(c.Param("postId"), 10, 32)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	var post model.Post
	if err := config.GetDB().Find(&post, postId).Error; err != nil {
		utils.InternalServerError(c, "post not found")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	var comments []model.Comment
	if err := config.GetDB().Preload("User").
		Where("post_id = ?", postId).
		Order("create_at desc").
		Limit(pageSize).
		Offset(offset).
		Find(&comments).Error; err != nil {
		utils.InternalServerError(c, "Failed to find comments")
	}
	var total int64
	config.GetDB().Model(&model.Comment{}).Where("post_id", postId).Count(&total)
	utils.Success(c, gin.H{
		"comments": comments,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})

}

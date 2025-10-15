package controller

import (
	"golang-task/task4/model"
	"golang-task/task4/utils"
	"golang-task/task4/config"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostController struct{}

type CreateRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required,min=1"`
}

type UpdateRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required,min=1"`
}

func (pc *PostController) CreatePost(c *gin.Context) {
	var createRequest CreateRequest
	if err := c.ShouldBindJSON(&createRequest); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	userId, exist := c.Get("userId")
	if !exist {
		utils.Unauthorized(c, "user not authenticated")
		return
	}
	post := model.Post{
		UserId:  userId.(uint),
		Title:   createRequest.Title,
		Content: createRequest.Content,
	}
	if err := config.GetDB().Create(&post).Error; err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}
	config.GetDB().Preload("User").First(&post, post.ID)
	utils.Success(c, post)
}

func (pc *PostController) updatePost(c *gin.Context) {
	postId, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	var updateRequest UpdateRequest
	if err := c.ShouldBindJSON(&updateRequest); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	userId, exist := c.Get("userId")
	if !exist {
		utils.Unauthorized(c, "user not authenticated")
		return
	}
	var post model.Post
	if err := config.GetDB().Where("id = ?", postId).First(&post).Error; err != nil {
		utils.InternalServerError(c, "post not found")
		return
	}

	if userId.(uint) != post.UserId {
		utils.Forbidden(c, "can update others\\' post ")
		return
	}
	post.Title = updateRequest.Title
	post.Content = updateRequest.Content

	if err := config.GetDB().Save(&post).Error; err != nil {
		utils.InternalServerError(c, "failed to update post")
		return
	}
	config.GetDB().Preload("User").First(&post, post.ID)
	utils.Success(c, post)

}

func (pc *PostController) GetPosts(c *gin.Context) {

	var posts []model.Post
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	if err := config.GetDB().Preload("User").
		Order("create_at desc").
		Limit(pageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		utils.InternalServerError(c, "Failed to get posts")
		return
	}
	var total int64
	config.GetDB().Model(&model.Post{}).Count(&total)
	utils.Success(c, gin.H{
		"posts":    posts,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func (pc *PostController) GetPost(c *gin.Context) {
	postId, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid post id")
		return
	}
	var post model.Post
	if err := config.GetDB().Preload("User").Preload("Comments.User").First(&post, postId).Error; err != nil {
		utils.InternalServerError(c, "can not find post")
		return
	}
	utils.Success(c, post)
}

func (pc *PostController) DeletePost(c *gin.Context) {
	postId, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid post id")
		return
	}
	userId, exists := c.Get("userId")
	if !exists {
		utils.Unauthorized(c, "you are not authenticated")
		return
	}
	var post model.Post
	if err := config.GetDB().Find(&post, postId).Error; err != nil {
		utils.InternalServerError(c, "post not found")
		return
	}
	if userId.(uint) != post.UserId {
		utils.Forbidden(c, "can not delte other\\' post")
		return
	}
	if err := config.GetDB().Delete(&post).Error; err != nil {
		utils.InternalServerError(c, "Failed to delete")
		return
	}

	utils.Success(c, gin.H{
		"message": "post deleted sucessfully",
	})

}

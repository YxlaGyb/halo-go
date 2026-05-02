package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/service"
)

type PostController struct {
	postService service.PostService
}

func NewPostController(postService service.PostService) *PostController {
	return &PostController{postService: postService}
}

func (c *PostController) CreatePost(ctx *gin.Context) {
	var post content.Post
	if err := ctx.ShouldBindJSON(&post); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if post.Metadata.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "post name is required"})
		return
	}

	if err := c.postService.CreatePost(ctx, &post); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, post)
}

func (c *PostController) GetPost(ctx *gin.Context) {
	name := ctx.Param("name")
	if name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	post, err := c.postService.GetPost(ctx, name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	ctx.JSON(http.StatusOK, post)
}

func (c *PostController) ListPosts(ctx *gin.Context) {
	opts := resource.ListOptions{
		Page:     1,
		PageSize: 20,
	}

	if page := ctx.Query("page"); page != "" {
		if p, err := parseInt(page); err == nil && p > 0 {
			opts.Page = p
		}
	}

	if size := ctx.Query("size"); size != "" {
		if s, err := parseInt(size); err == nil && s > 0 {
			opts.PageSize = s
		}
	}

	posts, _, err := c.postService.ListPosts(ctx, opts)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, posts)
}

func parseInt(s string) (int, error) {
	var result int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, nil
		}
		result = result*10 + int(c-'0')
	}
	return result, nil
}

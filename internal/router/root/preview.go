package root

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/content"
	"openolah/internal/router"
)

type PreviewRouter struct{}

func NewPreviewRouter() *PreviewRouter {
	return &PreviewRouter{}
}

func (r *PreviewRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	engine.GET("/preview/posts/:name", func(c *gin.Context) {
		name := c.Param("name")

		post := content.NewPost(name)
		if err := deps.ExtClient.Get(context.Background(), name, post); err != nil {
			c.String(http.StatusNotFound, "Post not found")
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"apiVersion": content.PostGroup + "/" + content.PostVersion,
			"kind":       content.PostKind,
			"metadata": map[string]interface{}{
				"name": post.Metadata.Name,
			},
			"spec": post.Spec,
		})
	})

	engine.GET("/preview/singlepages/:name", func(c *gin.Context) {
		name := c.Param("name")

		page := content.NewSinglePage(name)
		if err := deps.ExtClient.Get(context.Background(), name, page); err != nil {
			c.String(http.StatusNotFound, "SinglePage not found")
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"apiVersion": content.SinglePageGroup + "/" + content.SinglePageVersion,
			"kind":       content.SinglePageKind,
			"metadata": map[string]interface{}{
				"name": page.Metadata.Name,
			},
			"spec": page.Spec,
		})
	})
}

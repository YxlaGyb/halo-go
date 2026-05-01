package router

import (
	"context"
	"fmt"
	"net/http"

	"openolah/internal/extension/core"

	"github.com/gin-gonic/gin"
)

func (tr *ThemeRouter) renderTemplate(c *gin.Context, templatePath string, data PageData) {
	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	content, err := tr.templateEngine.Render(theme.GetName(), templatePath, data)
	if err != nil {
		fmt.Printf("Template render error: %v\n", err)
		c.String(http.StatusInternalServerError, "Template render error")
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, content)
}

func (tr *ThemeRouter) incrementPostVisit(postName string) {
	counter := core.NewCounter(postName)

	if err := tr.client.Get(context.Background(), postName, counter); err == nil {
		counter.Spec.Visit++
		tr.client.Update(context.Background(), counter)
		return
	}

	counter.Spec.Visit = 1
	tr.client.Create(context.Background(), counter)
}

func (tr *ThemeRouter) getPostStats(postName string) PostStatsView {
	counter := core.NewCounter(postName)

	if err := tr.client.Get(context.Background(), postName, counter); err == nil {
		return PostStatsView{
			Visit:   int(counter.Spec.Visit),
			Upvote:  int(counter.Spec.Upvote),
			Comment: int(counter.Spec.ApprovedComment),
		}
	}

	altName := "posts-" + postName
	if err := tr.client.Get(context.Background(), altName, counter); err == nil {
		return PostStatsView{
			Visit:   int(counter.Spec.Visit),
			Upvote:  int(counter.Spec.Upvote),
			Comment: int(counter.Spec.ApprovedComment),
		}
	}

	altName2 := "post-" + postName
	if err := tr.client.Get(context.Background(), altName2, counter); err == nil {
		return PostStatsView{
			Visit:   int(counter.Spec.Visit),
			Upvote:  int(counter.Spec.Upvote),
			Comment: int(counter.Spec.ApprovedComment),
		}
	}

	return PostStatsView{Visit: 0, Upvote: 0, Comment: 0}
}

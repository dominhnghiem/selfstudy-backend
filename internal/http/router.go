package http

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/dominhnghiem/selfstudy-project/backend/internal/domain/category"
	"github.com/dominhnghiem/selfstudy-project/backend/internal/domain/comment"
	"github.com/dominhnghiem/selfstudy-project/backend/internal/domain/post"
	"github.com/dominhnghiem/selfstudy-project/backend/internal/domain/user"
)

func RegisterRoutes(e *echo.Echo, uh *user.Handler, ph *post.Handler, ch *category.Handler, cmh *comment.Handler) {
	RegisterMiddlewares(e)

	api := e.Group("/api/v1")
	api.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	users := api.Group("/users")
	users.POST("", uh.Create)
	users.GET("", uh.List)
	users.GET("/:id", uh.Get)
	users.PUT("/:id", uh.Update)
	users.DELETE("/:id", uh.Delete)

	posts := api.Group("/posts")
	posts.POST("", ph.Create)
	posts.GET("", ph.List)
	posts.GET("/:id", ph.Get)
	posts.PUT("/:id", ph.Update)
	posts.DELETE("/:id", ph.Delete)

	cats := api.Group("/categories")
	cats.POST("", ch.Create)
	cats.GET("", ch.List)
	cats.GET("/:id", ch.Get)
	cats.PUT("/:id", ch.Update)
	cats.DELETE("/:id", ch.Delete)

	comments := api.Group("/comments")
	comments.POST("", cmh.Create)
	comments.GET("", cmh.List)
	comments.GET("/:id", cmh.Get)
	comments.PUT("/:id", cmh.Update)
	comments.DELETE("/:id", cmh.Delete)
}

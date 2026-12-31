package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"personal-blog/server/internal/handler"
	"personal-blog/server/internal/middleware"
)

func New(app *handler.App) *gin.Engine {
	if app.Cfg.AppEnv != "development" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(app.Cfg.CORSOrigins))
	r.MaxMultipartMemory = 32 << 20 // 32MB

	r.GET("/api/health", func(c *gin.Context) {
		dbOK := false
		if sqlDB, err := app.DB.DB(); err == nil && sqlDB.Ping() == nil {
			dbOK = true
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"status": "ok",
				"db":     dbOK,
				"redis":  app.Redis != nil,
				"oss":    app.OSS != nil,
			},
		})
	})

	api := r.Group("/api")
	{
		// 公开读
		api.GET("/home", app.Home)
		api.GET("/profile", app.GetProfile)
		api.GET("/areas/:key", app.GetArea)
		api.GET("/updates/:id", app.GetUpdate)
		api.GET("/life/collections", app.ListLifeCollections)
		api.GET("/life/collections/:slug", app.GetLifeCollection)
		api.GET("/posts", app.ListPosts)
		api.GET("/posts/:id", app.GetPost)
		api.GET("/guestbook", app.ListGuestbook)
		api.POST("/guestbook", app.CreateGuestbook)
		api.POST("/stats/view", app.RecordView)
		api.GET("/stats", app.GetStats)

		// 管理端
		admin := api.Group("/admin")
		admin.POST("/login", app.Login)
		admin.Use(middleware.Auth(app.Cfg.JWTSecret))
		{
			admin.GET("/me", app.Me)
			admin.POST("/upload", app.Upload)

			admin.PUT("/profile", app.UpdateProfile)
			admin.PUT("/content", app.SaveAllContent)

			admin.GET("/areas", app.AdminListAreas)
			admin.POST("/areas", app.CreateArea)
			admin.PUT("/area-order", app.ReorderAreas)
			admin.PUT("/areas/:id", app.UpdateArea)
			admin.DELETE("/areas/:id", app.DeleteArea)

			admin.POST("/area-categories", app.CreateCategory)
			admin.PUT("/area-categories/:id", app.UpdateCategory)
			admin.DELETE("/area-categories/:id", app.DeleteCategory)

			admin.GET("/updates", app.AdminListUpdates)
			admin.POST("/updates", app.CreateUpdate)
			admin.PUT("/updates/:id", app.UpdateUpdate)
			admin.DELETE("/updates/:id", app.DeleteUpdate)

			admin.GET("/life-collections", app.AdminListLifeCollections)
			admin.POST("/life-collections", app.CreateLifeCollection)
			admin.PUT("/life-collections/:id", app.UpdateLifeCollection)
			admin.DELETE("/life-collections/:id", app.DeleteLifeCollection)
			admin.POST("/life-collections/:id/images", app.AddLifeImage)
			admin.DELETE("/life-images/:id", app.DeleteLifeImage)

			admin.GET("/tech-groups", app.AdminListTechGroups)
			admin.POST("/tech-groups", app.CreateTechGroup)
			admin.PUT("/tech-groups/:id", app.UpdateTechGroup)
			admin.DELETE("/tech-groups/:id", app.DeleteTechGroup)

			admin.GET("/posts", app.AdminListPosts)
			admin.POST("/posts", app.CreatePost)
			admin.PUT("/posts/:id", app.UpdatePost)
			admin.PATCH("/posts/:id/status", app.UpdatePostStatus)
			admin.DELETE("/posts/:id", app.DeletePost)

			admin.GET("/guestbook", app.AdminListGuestbook)
			admin.PATCH("/guestbook/:id/status", app.UpdateGuestbookStatus)
			admin.DELETE("/guestbook/:id", app.DeleteGuestbook)
		}
	}
	return r
}

package routes

import (
	"net/http"
	controller "slavpanel/app/api/controllers"
	"slavpanel/app/api/middleware"

	"github.com/gin-gonic/gin"
)

func Attach(app *gin.Engine, c *controller.Controller) {

	app.Use(middleware.ErrorHandler())
	protected := app.Group("/")
	protected.Use(middleware.AuthMiddleware())

	adminGroup := protected.Group("/")
	adminGroup.Use(middleware.AdminMiddleware())
	notesGroup := protected.Group("/notes")

	// ********** Public Paths ********** //
	{
		app.GET("/login", func(ctx *gin.Context) {
			ctx.HTML(http.StatusOK, "login", gin.H{
				"content": "login page",
			})
		})

		app.POST("/login", c.Login)

		app.GET("/signup", func(ctx *gin.Context) {
			ctx.HTML(http.StatusOK, "signup", gin.H{
				"content": "signup page",
			})
		})
		app.POST("/signup", c.Signup)

		app.GET("/logout", c.Logout)
	}

	// ********** Protected Paths ********** //
	{
		protected.GET("/", c.Home)
		protected.GET("/test_tab", c.TestTab)
		protected.POST("/check-username", c.TestPost)
		protected.GET("/profile", c.Profile)
		protected.GET("/home_security", c.HomeSecurity)

		// **** Notes **** //
		{
			notesGroup.GET("/", c.Notes)

			// API endpoints
			notesGroup.POST("/api/sections", c.CreateSection)
			notesGroup.PUT("/api/sections/:id", c.EditSection)
			notesGroup.DELETE("/api/sections/:id", c.DeleteSection)

			notesGroup.POST("/api/notes", c.CreateNote)
			notesGroup.PUT("/api/notes/:id", c.EditNote)
			notesGroup.DELETE("/api/notes/:id", c.DeleteNote)
			notesGroup.GET("/api/notes/:id", c.GetNoteJSON)

			// Todo API endpoints
			notesGroup.POST("/api/todo-lists", c.CreateTodoList)
			notesGroup.DELETE("/api/todo-lists/:id", c.DeleteTodoList)
			notesGroup.POST("/api/todo-items", c.CreateTodoItem)
			notesGroup.PUT("/api/todo-items/:id", c.UpdateTodoItem)
			notesGroup.DELETE("/api/todo-items/:id", c.DeleteTodoItem)

		}

		// **** Calendar **** //
		{
			protected.GET("/calendar", c.Calendar)
			protected.GET("/calendar/new", c.NewReminder)
			protected.POST("/calendar/new", c.CreateReminder)
		}
	}

	// ********** Admin privileges paths ********** //
	{
		adminGroup.GET("/metadata_dir/*filepath", c.MetadataDir)
		adminGroup.GET("/metadata_reader", c.MetadataReader)
		adminGroup.POST("/metadata_reader", c.MetadataReader)
	}

}

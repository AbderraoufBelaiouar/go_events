package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (app *application) routes() http.Handler {
	router := gin.Default()
	v1 := router.Group("/api/v1")
	{
		v1.GET("/events", app.getAllEvents)

		v1.GET("/events/:id", app.getEvent)

		v1.POST("/auth/register", app.registerUser)
		v1.POST("/auth/login", app.loginUser)

		v1.GET("/attendees/:id/events", app.getEventsByAttendee)

	}
	authGroup := v1.Group("/")
	authGroup.Use(app.AuthMiddleware())
	{
		authGroup.POST("/events", app.createEvent)
		authGroup.PUT("/events/:id", app.updateEvent)
		authGroup.DELETE("/events/:id", app.deleteEvent)
		authGroup.POST("/events/:id/attendees/:userId", app.addAttendeeToEvent)
		authGroup.DELETE("/events/:id/attendees/:userId", app.deleteAttendeeFromEvent)

	}
	router.GET("/swagger/*any",func(ctx *gin.Context) {
		if ctx.Request.RequestURI == "/swagger/" {
			ctx.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
			return
		}
		ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("http://localhost:8080/swagger/doc.json"))(ctx)
	})
	return router
}

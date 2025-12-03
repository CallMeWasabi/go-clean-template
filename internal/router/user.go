package router

func newUserRoutes(r *Router) {
	r.g.POST("/users", r.handlers.User.Store)
	r.g.GET("/users", r.handlers.User.Fetch)
	r.g.GET("/users/:userId", r.handlers.User.GetByID)
	r.g.PATCH("/users/:userId", r.handlers.User.Update)
	r.g.DELETE("/users/:userId", r.handlers.User.Delete)
}

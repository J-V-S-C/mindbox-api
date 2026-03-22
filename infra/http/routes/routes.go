package routes

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/J-V-S-C/MindBox/infra/graph"
	"github.com/J-V-S-C/MindBox/infra/http/controllers"
	"github.com/J-V-S-C/MindBox/infra/http/middlewares"
	"github.com/J-V-S-C/MindBox/internal/database"
	"github.com/gin-gonic/gin"
	"github.com/vektah/gqlparser/v2/ast"
)

func ginCorsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		if strings.HasSuffix(origin, ".vercel.app") || origin == "http://localhost:3000" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		}

		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	}
}

func RegisterUserRoutes(router *gin.Engine, db *sql.DB) {
	userRepo := database.NewUserRepository(db)
	userController := controllers.NewUserController(userRepo)

	userGroup := router.Group("/users")
	{
		userGroup.GET("", userController.GetAllUsers)
		userGroup.GET("/:id", userController.GetUser)
		userGroup.POST("/register", userController.CreateUser)
		userGroup.POST("/login", userController.Login)
		userGroup.PUT("/:id", userController.UpdateUser)
		userGroup.DELETE("/:id", userController.DeleteUser)
	}
}

func RegisterGraphQLRoutes(router *gin.Engine, srv *handler.Server) {
	authGroup := router.Group("/")
	authGroup.Use(middlewares.AuthMiddleware())
	authGroup.POST("/query", gin.WrapH(srv))
}

func SetupRouter(db *sql.DB) *gin.Engine {
	roadmapDB := database.NewRoadmapRepository(db)
	categoryDB := database.NewCategoryRepository(db)
	taskDB := database.NewTaskRepository(db)

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{
		RoadmapDB:  roadmapDB,
		CategoryDB: categoryDB,
		TaskDB:     taskDB,
	}}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	r := gin.Default()
	r.Use(ginCorsMiddleware())

	RegisterUserRoutes(r, db)

	r.GET("/", gin.WrapH(playground.Handler("GraphQL playground", "/query")))
	r.GET("/query", gin.WrapH(srv))

	RegisterGraphQLRoutes(r, srv)

	return r
}

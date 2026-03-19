package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/J-V-S-C/MindBox/graph"
	"github.com/J-V-S-C/MindBox/http/routes"
	"github.com/J-V-S-C/MindBox/internal/database"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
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

func main() {

	db := database.Connect()
	defer db.Close()

	port := os.Getenv("PORT")
	if port == "" {
		panic("Application PORT is required")
	}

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

	// Inicializa o Engine do Gin
	r := gin.Default()
	r.Use(ginCorsMiddleware())

	// Registra rotas HTTP nativas REST no Gin (nossos usuários)
	routes.RegisterUserRoutes(r, db)

	// Wrappa os handlers do Gqlgen dentro do Gin
	r.GET("/", gin.WrapH(playground.Handler("GraphQL playground", "/query")))
	r.POST("/query", gin.WrapH(srv))
	r.GET("/query", gin.WrapH(srv))

	log.Printf("you should connect to http://localhost:%s/ for GraphQL playground", port)
	
	// Roda o servidor na porta (ex: :8080 ou 3333)
	log.Fatal(r.Run(":" + port))
}

func CheckError(err error) {
	if err != nil {
		panic(err)
	}
}

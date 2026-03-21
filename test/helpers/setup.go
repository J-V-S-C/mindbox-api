package helpers

import (
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/J-V-S-C/MindBox/graph"
	"github.com/J-V-S-C/MindBox/http/routes"
	"github.com/J-V-S-C/MindBox/internal/database"
	_ "github.com/lib/pq"
	"github.com/gin-gonic/gin"
	"github.com/vektah/gqlparser/v2/ast"
)

const defaultTestDSN = "host=localhost user=joao password=123456 dbname=mindbox_test port=5433 sslmode=disable"

func testDSN() string {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		return url
	}
	return defaultTestDSN
}

// SetupTestRouter spins up a fully wired Gin engine backed by the test DB.
// It reads TEST_DATABASE_URL — never touches the prod DB_* env vars.
func SetupTestRouter() *gin.Engine {
	db := database.ConnectWithDSN(testDSN())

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

	gin.SetMode(gin.TestMode)
	r := gin.Default()

	routes.RegisterUserRoutes(r, db)
	r.POST("/query", gin.WrapH(srv))

	return r
}

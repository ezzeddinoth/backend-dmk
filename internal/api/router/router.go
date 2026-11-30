package router

import (
	"dhkr/internal/api/handler"
	"dhkr/internal/build"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	_ "dhkr/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Router interface {
	SetupRouter()
	Run()
}
type router struct {
	engine      *gin.Engine
	address     string
	releaseMode bool

	countHandler handler.CountHandler
}

func NewRouter() Router {
	release := !build.Get().IsDevelopment()
	if release {
		gin.SetMode(gin.ReleaseMode)
	}

	STATION_ADRESS := ":8080"
	if os.Getenv("ROUTER_ADRESS") != "" {
		STATION_ADRESS = os.Getenv("ROUTER_ADRESS")
	}

	return &router{
		engine:      gin.Default(),
		address:     STATION_ADRESS,
		releaseMode: release,

		countHandler: handler.NewCountHandler(),
	}
}

func (r *router) SetupRouter() {
	gin.EnableJsonDecoderDisallowUnknownFields()

	r.engine.SetTrustedProxies(nil)
	r.engine.Use(cors.New(corsConfig()))

	r.addRoutes()
}

func (r *router) Run() {
	log.Printf("start DFI-UI-Backend Server on %s", r.address)
	if err := r.engine.Run(r.address); err != nil {
		log.Fatalf("could not start DFI-UI-Backend Server: %v", err)
	}
}

func (r *router) addCountRoutes(routerGroup *gin.RouterGroup) {
	count := routerGroup.Group("count")
	{
		count.GET(":id", r.countHandler.GetCount)
		count.PUT(":id", r.countHandler.PutCount)

	}
}

func (r *router) addUI() {
	distPath := "../dist"

	r.engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		// Never handle API requests as frontend requests
		if path == "/api" || strings.HasPrefix(path, "/api/") {
			c.Status(http.StatusNotFound)
			return
		}

		// Check whether the requested file exists
		filePath := filepath.Join(distPath, filepath.FromSlash(path))

		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			c.File(filePath)
			return
		}

		// Missing static assets should return 404, not index.html
		if strings.HasPrefix(path, "/assets/") {
			c.Status(http.StatusNotFound)
			return
		}

		// React SPA fallback
		c.File(filepath.Join(distPath, "index.html"))
	})
}

func (r *router) addRoutes() {
	public := r.engine.Group("/api")

	r.addCountRoutes(public)
	r.addUI()

	if !r.releaseMode {
		r.engine.GET("/api/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		log.Printf("swagger ui: http://localhost%s/api/swagger/index.html", r.address)
	}
}

func corsConfig() cors.Config {
	config := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		AllowOrigins:     []string{"https://HSDJASPEWQEJJDMASDQEPJHWQeqwkjegvehjkekhwq3123gkjdbsahsvdfasjhvcasmvc gejhc"},
	}
	/*allowed := ""
	if allowed != "" {
		config.AllowOrigins = strings.Split(allowed, ";")
	}*/

	return config
}

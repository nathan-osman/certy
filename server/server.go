package server

import (
	"context"
	"embed"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"slices"

	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/nathan-osman/certy/storage"
)

var (
	//go:embed static
	staticFS embed.FS

	splitPathRegExp = regexp.MustCompile(
		`/([0-9a-f]{12}(?:/[0-9a-f]{12})*)(?:/(\w+))?`,
	)

	methodsGet     = []string{http.MethodGet}
	methodsPost    = []string{http.MethodPost}
	methodsGetPost = []string{http.MethodGet, http.MethodPost}
)

type internalRoute struct {
	methods []string
	handler func(*gin.Context, string)
}

// Server provides the web interface for interacting with the CA and
// certificate functions in the storage package.
type Server struct {
	server  http.Server
	logger  *slog.Logger
	storage *storage.Storage
	routes  map[string]internalRoute
}

// New create a new Server instance.
func New(cfg *Config) (*Server, error) {

	// Switch to release mode when debug mode is enabled
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	var (
		r = gin.New()
		s = &Server{
			server: http.Server{
				Addr:    cfg.Addr,
				Handler: r,
			},
			logger:  cfg.Logger,
			storage: cfg.Storage,
		}
	)

	// Configure the logger
	if s.logger == nil {
		s.logger = slog.Default()
	}
	s.logger = s.logger.With("package", "server")

	// Handle errors gracefully
	r.Use(gin.CustomRecovery(s.errorHandler))

	// Handle 404 page not found
	r.NoRoute(s.e404Handler)

	// In order to provide URLs of the format:
	//
	// / [root] / [intermediate] / [leaf] / [action]
	//
	// ...some custom routing logic is required (unfortunately)
	r.Use(func(c *gin.Context) {
		if s.routePath(c) {
			c.Abort()
		}
	})

	// Static files (use FS if running in debug)
	var serveFS static.ServeFileSystem
	if cfg.Debug {
		serveFS = static.LocalFile("server/static", false)
	} else {
		f, err := static.EmbedFolder(staticFS, "static")
		if err != nil {
			return nil, err
		}
		serveFS = f
	}
	r.Use(static.Serve("/static", serveFS))

	// Populate the route map
	s.routes = map[string]internalRoute{
		"": {
			methods: methodsGet,
			handler: s.certView,
		},
		"validate": {
			methods: methodsPost,
			handler: s.certValidate,
		},
		"export": {
			methods: methodsPost,
			handler: s.certExport,
		},
		"new": {
			methods: methodsGetPost,
			handler: s.certNew,
		},
		"pkcs12": {
			methods: methodsGetPost,
			handler: s.certPKCS12,
		},
		"delete": {
			methods: methodsGetPost,
			handler: s.certDelete,
		},
	}

	// Listen for connections in a separate goroutine
	go func() {
		defer s.logger.Info("server stopped")
		s.logger.Info("server started")
		if err := s.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error(err.Error())
		}
	}()

	return s, nil
}

func (s *Server) routePath(c *gin.Context) bool {

	p := c.Request.URL.Path

	// Show the home page for GET /
	if p == "/" && c.Request.Method == http.MethodGet {
		s.index(c)
		return true
	}

	// Page for creating new root certificates
	if p == "/new" && slices.Contains(methodsGetPost, c.Request.Method) {
		s.certNew(c, "")
		return true
	}

	// Split the path into / [cert] / [action]
	v := splitPathRegExp.FindStringSubmatch(p)
	if len(v) < 2 {
		return false
	}

	// Check if the action is in the route slice
	r, ok := s.routes[v[2]]
	if !ok {
		return false
	}

	// Check if the method is allowed
	if !slices.Contains(r.methods, c.Request.Method) {
		return false
	}

	// Route the request
	r.handler(c, v[1])
	return true
}

// Close shuts down the server.
func (s *Server) Close() {
	s.server.Shutdown(context.Background())
}

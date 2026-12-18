package app

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rodericliu/gbstudy/backend/internal/auth"
	"github.com/rodericliu/gbstudy/backend/internal/cache"
	"github.com/rodericliu/gbstudy/backend/internal/config"
	"github.com/rodericliu/gbstudy/backend/internal/handler"
	"github.com/rodericliu/gbstudy/backend/internal/link"
	"github.com/rodericliu/gbstudy/backend/internal/middleware"
	"github.com/rodericliu/gbstudy/backend/internal/service"
	"github.com/rodericliu/gbstudy/backend/internal/staticweb"
	"github.com/rodericliu/gbstudy/backend/internal/user"
)

type Server struct {
	cfg    config.Config
	pool   *pgxpool.Pool
	redis  *redis.Client
	router chi.Router
}

func NewServer(cfg config.Config, pool *pgxpool.Pool, rdb *redis.Client) *Server {
	linkStore := link.NewStore(pool)
	var lc *cache.LinkCache
	if rdb != nil {
		lc = cache.NewLinkCache(rdb)
	}
	linkSvc := &service.Link{Store: linkStore, Cache: lc}
	userStore := user.NewStore(pool)

	authH := &handler.Auth{Pool: pool, Users: userStore, SessionTTL: cfg.SessionTTL}
	linksH := &handler.Links{Store: linkStore, Service: linkSvc}
	adminH := &handler.Admin{Store: linkStore, Service: linkSvc}
	redirH := &handler.Redirect{Service: linkSvc, Store: linkStore, Config: cfg}

	sessionLookup := func(ctx context.Context, token string) (*auth.SessionUser, error) {
		return auth.LookupSession(ctx, pool, token)
	}
	sess := middleware.Services{Config: cfg, Session: sessionLookup}

	r := chi.NewRouter()
	// 不使用 chi RealIP：它会在可信代理判断之前用 X-Forwarded-For 改写 RemoteAddr。
	r.Use(chimw.RequestID)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.Session(sess))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api", func(api chi.Router) {
		api.Use(middleware.CSRF(cfg))
		api.Route("/auth", func(ar chi.Router) {
			ar.Post("/register", authH.Register)
			ar.Post("/login", authH.Login)
			ar.Post("/logout", authH.Logout)
			ar.With(middleware.RequireLogin).Get("/me", authH.Me)
		})
		api.Route("/links", func(lr chi.Router) {
			lr.Use(middleware.RequireLogin)
			lr.Post("/", linksH.Create)
			lr.Get("/", linksH.List)
			lr.Delete("/{id}", linksH.Delete)
			lr.Get("/{id}/stats", linksH.Stats)
		})
		api.Route("/admin", func(ad chi.Router) {
			ad.Use(middleware.RequireLogin, middleware.RequireAdmin)
			ad.Get("/links", adminH.ListLinks)
			ad.Post("/links/{id}/disable", adminH.Disable)
			ad.Post("/links/{id}/enable", adminH.Enable)
		})
	})

	static, _ := staticweb.New(cfg.FrontendDist)
	if static != nil {
		r.Get("/", static.ServeIndex)
		r.Get("/login", static.ServeIndex)
		r.Get("/register", static.ServeIndex)
		r.Get("/dashboard", static.ServeIndex)
		r.Get("/admin", static.ServeIndex)
		r.Get("/favicon.svg", func(w http.ResponseWriter, req *http.Request) {
			if !static.TryServeRootFile(w, req, "favicon.svg") {
				http.NotFound(w, req)
			}
		})
		r.Handle("/assets/*", static.AssetsHandler())
	}

	r.Get("/{slug}", func(w http.ResponseWriter, req *http.Request) {
		slug := chi.URLParam(req, "slug")
		if static != nil && static.TryServeRootFile(w, req, slug) {
			return
		}
		redirH.ServeSlug(w, req, slug)
	})

	if static != nil {
		r.NotFound(static.NotFound)
	}

	return &Server{cfg: cfg, pool: pool, redis: rdb, router: r}
}

func (s *Server) Handler() http.Handler {
	return s.router
}
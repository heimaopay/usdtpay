package router

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/v03413/bepusdt/app/conf"
	"github.com/v03413/bepusdt/app/log"
	"github.com/v03413/bepusdt/app/model"
	"github.com/v03413/go-cache"
)

var engine *gin.Engine
var authRoute = make(map[string]bool)
var secureRoute = make(map[string]struct{})

func Handler() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	engine = gin.New()
	session := memstore.NewStore([]byte(model.GetK(model.AdminSecret)))
	session.Options(sessions.Options{
		MaxAge:   86400,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
	})

	engine.Use(sessions.Sessions("session", session))
	engine.Use(gin.LoggerWithWriter(log.GetWriter()), gin.Recovery())
	engine.Use(sessionAuth(), copyright())
	engine.NoRoute(noRoute())
	engine.GET("/", func(ctx *gin.Context) {
		if !model.IsInstalled() {
			model.InstallLock()
			ctx.HTML(200, "installed.html", model.GetInstallInfo())

			return
		}

		sess := sessions.Default(ctx)
		if secure, ok := sess.Get(conf.AdminSecureK).(bool); ok && secure {
			ctx.HTML(200, "secure.html", gin.H{})
			return
		}

		// 根路径跳转：优先取后台配置 home_redirect_url；未配置时兜底跳转默认仓库地址
		url := model.GetC(model.HomeRedirectUrl)
		if url == "" {
			url = conf.Github
		}
		if url != "" {
			ctx.Redirect(302, url)
			return
		}

		ctx.HTML(200, "index.html", gin.H{"title": conf.Desc, "url": conf.Github})
	})

	{
		staticInit(engine)
		epusdtInit(engine)
		epayInit(engine)
		payInit(engine)
		adminInit(engine)
		authInit(engine)
		merchantInit(engine)
	}

	return engine
}

func sessionAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if conf.Debug {
			ctx.Next()
			return
		}

		var route = fmt.Sprintf("%s.%s", ctx.Request.Method, ctx.Request.URL.Path)
		if _, ok := secureRoute[route]; ok {
			sess := sessions.Default(ctx)
			if secure, ok := sess.Get(conf.AdminSecureK).(bool); !ok || !secure {
				ctx.JSON(403, gin.H{"code": 403, "msg": "unauthorized access"})
				ctx.Abort()
				return
			}
		}

		var need, ok = authRoute[route]
		if !ok || !need {
			ctx.Next()
			return
		}

		token, ok := cache.Get(conf.AdminTokenK)
		if !ok {
			ctx.JSON(403, gin.H{"code": 403, "msg": "token expired, please login again"})
			ctx.Abort()
			return
		}

		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(403, gin.H{"code": 403, "msg": "missing authorization token"})
			ctx.Abort()
			return
		}

		if subtle.ConstantTimeCompare([]byte(cast.ToString(token)), []byte(authHeader)) != 1 {
			ctx.JSON(403, gin.H{"code": 403, "msg": "invalid authorization token"})
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

func noRoute() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		p := ctx.Request.URL.Path

		// 安全入口：同时兼容根路径部署与 /secure 前缀部署
		entrance := model.GetC(model.AdminSecure)
		if entrance != "" && (p == entrance || p == "/secure"+entrance) {
			session := sessions.Default(ctx)
			session.Set(conf.AdminSecureK, true)
			_ = session.Save()

			ctx.Redirect(http.StatusFound, "/#/login")

			return
		}

		// 后台 SPA 兜底：/secure、/secure/、/secure/<任意前端路由> 全部回落到 secure.html，
		// 解决 hash/history 路由下刷新或直接访问后台子路径时 Gin 返回 404 的问题。
		// 此处只输出静态入口 HTML，所有数据接口仍由 sessionAuth 的 secureRoute 双重校验保护。
		if p == "/secure" || strings.HasPrefix(p, "/secure/") {
			// 带扩展名的请求当作静态资源，缺失时返回真正的 404，避免把 HTML 当 js/css 返回。
			if path.Ext(p) != "" {
				ctx.Status(http.StatusNotFound)
				return
			}

			ctx.HTML(http.StatusOK, "secure.html", gin.H{})

			return
		}

		ctx.Status(http.StatusNotFound)
	}
}

func copyright() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Writer.Header().Set("Payment-Gateway", "https://github.com/v03413/BEpusdt")
	}
}

func PostRegister(router *gin.RouterGroup, relativePath string, checkAuth bool, handlers ...gin.HandlerFunc) {
	var route = fmt.Sprintf("POST.%s%s", router.BasePath(), relativePath)

	authRoute[route] = checkAuth
	secureRoute[route] = struct{}{}

	router.POST(relativePath, handlers...)
}

func GetRegister(router *gin.RouterGroup, relativePath string, checkAuth bool, handlers ...gin.HandlerFunc) {
	var route = fmt.Sprintf("GET.%s%s", router.BasePath(), relativePath)

	authRoute[route] = checkAuth
	secureRoute[route] = struct{}{}

	router.GET(relativePath, handlers...)
}

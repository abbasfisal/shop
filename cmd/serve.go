package cmd

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"shop/bootstrap"
	"shop/infrastructure/database/postgres"
	"shop/infrastructure/events"
	AdminRoutes "shop/interfaces/http/routes"
	PublicRoutes "shop/interfaces/http/routes"
	"shop/pkg/logging"
	"shop/pkg/util"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	ptime "github.com/yaa110/go-persian-calendar"
)

func RunServe() {

	dependencies, err := bootstrap.Initialize()
	if err != nil {
		log.Fatal("[x] error initializing project :", err)
	}

	//eventManager dependencies : note: we have to prevent cycle import ,
	//									therefor we create another dependency struct
	eventManagerDep := events.EventManagerDep{
		AsynqClient: dependencies.AsynqClient,
		DB:          dependencies.DB,
		RedisClient: dependencies.RedisClient,
	}
	em := events.NewEventManager(&eventManagerDep)

	// graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go RunWorker(ctx, dependencies, em)    // run Asynq worker
	go RunScheduler(ctx, dependencies, em) // run Asynq Schedule

	go RunHttpServer(ctx, dependencies, em) // run http server

	select {
	case <-ctx.Done():

		log.Println("[Shutting down] Closing database connections and external clients... after 5 second")

		<-time.After(time.Second) // shut down after 5 second

		postgres.Close()
		dependencies.AsynqClient.Close()

		logging.Log.Info("gracefully Shutdown complete ,All resources released")

	}
}

func RunHttpServer(ctx context.Context, dependencies *bootstrap.Dependencies, em *events.EventManager) {
	r := gin.Default()

	if viper.GetBool("APP_DEBUG") == true {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r.SetFuncMap(template.FuncMap{
		"stringToUint": util.StringToUint,
		"hasSuffix":    util.HasSuffix,
		// safeHTML marks an admin-authored string (e.g. the rich-text product
		// description) as trusted HTML so it renders as markup instead of being
		// escaped. Only use it for content written by admins in the panel.
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
		// formatNumber groups an unsigned integer with thousands separators
		// (e.g. 104000 → "104,000"). The .fanumber CSS/JS class then converts
		// the digits to Persian, so prices read cleanly in the storefront.
		"formatNumber": func(v uint) string {
			s := strconv.FormatUint(uint64(v), 10)
			neg := false
			if len(s) > 0 && s[0] == '-' {
				neg = true
				s = s[1:]
			}
			var b strings.Builder
			for i, r := range s {
				if i > 0 && (len(s)-i)%3 == 0 {
					b.WriteByte(',')
				}
				b.WriteRune(r)
			}
			if neg {
				return "-" + b.String()
			}
			return b.String()
		},
		// hasPrefix is the mirror of hasSuffix (used to tell an uploaded
		// image path from a bundled /assets one in the hero slider).
		"hasPrefix": func(s, prefix string) bool {
			return len(s) >= len(prefix) && s[:len(prefix)] == prefix
		},
		// sub/add: small integer arithmetic for template counters
		"sub": func(a, b interface{}) int {
			ai, _ := a.(int)
			bi, _ := b.(int)
			return ai - bi
		},
		"add": func(a, b interface{}) int {
			ai, _ := a.(int)
			bi, _ := b.(int)
			return ai + bi
		},
		// dateValue formats a time.Time / *time.Time for <input type="date"> (YYYY-MM-DD)
		"dateValue": func(v interface{}) string {
			switch t := v.(type) {
			case time.Time:
				return t.Format("2006-01-02")
			case *time.Time:
				if t == nil {
					return ""
				}
				return t.Format("2006-01-02")
			default:
				return ""
			}
		},
		// jalaliDate formats a Gregorian time.Time / *time.Time as a Jalali
		// (Shamsi) date string, e.g. 1403/09/12.
		"jalaliDate": func(v interface{}) string {
			var t time.Time
			switch x := v.(type) {
			case time.Time:
				t = x
			case *time.Time:
				if x == nil {
					return ""
				}
				t = *x
			default:
				return ""
			}
			return ptime.New(t).Format("yyyy/MM/dd")
		},
	})
	setupSessions(r)
	setupRoutes(ctx, r, dependencies, em)

	addr := fmt.Sprintf("%s:%s", os.Getenv("APP_HOST"), os.Getenv("APP_PORT"))
	log.Printf("[start server ]: http://%s\n", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalln("[Server start failed]: ", err)
	}
}

func setupSessions(r *gin.Engine) {
	store := cookie.NewStore([]byte(viper.GetString("App.Key")))
	r.Use(sessions.Sessions("session", store))
}

func setupRoutes(ctx context.Context, r *gin.Engine, dep *bootstrap.Dependencies, em *events.EventManager) {

	wd, _ := os.Getwd()

	r.Use(noCacheAssets())

	r.LoadHTMLGlob(filepath.Join(wd, "templates", "*", "*.html")) // templates/{admin,site,layouts,errors}/*.html

	r.Static("/uploads", filepath.Join(wd, "public", "uploads"))
	r.Static("/assets", filepath.Join(wd, "public"))

	r.StaticFile("/favicon.ico", filepath.Join(wd, "public", "shop", "img", "seller-logo.png"))

	AdminRoutes.SetAdminRoutes(r, dep)
	PublicRoutes.SetPublic(r, dep, em)

	r.GET("/500", func(c *gin.Context) {
		c.HTML(http.StatusInternalServerError, "templates/html/errors/500", nil)
	})
}

// noCacheAssets forces browsers to revalidate /assets responses (JS/CSS)
// instead of heuristic caching: file responses carry Last-Modified but no
// Cache-Control, so an updated storefront script (e.g. tsearch.js) could
// otherwise stay stale in the browser for days and the new behaviour would
// silently never reach users. Revalidation still returns 304 when the file
// is unchanged, so the cost is one cheap conditional request per asset.
func noCacheAssets() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/assets/") {
			c.Header("Cache-Control", "no-cache, must-revalidate")
		}
		c.Next()
	}
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "run http server + worker + scheduler",
	Run: func(cmd *cobra.Command, args []string) {
		RunServe()
	},
}

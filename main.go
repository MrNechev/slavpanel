package main

import (
	"fmt"
	"html/template"
	"os"
	"os/signal"
	"slavpanel/app/api/business"
	controller "slavpanel/app/api/controllers"
	"slavpanel/app/api/middleware"
	"slavpanel/app/api/routes"
	"slavpanel/app/database"
	"slavpanel/app/foundation/config"
	"slavpanel/app/foundation/logger"
	"strings"
	"syscall"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"

	"github.com/sirupsen/logrus"
)

func main() {
	go handleUnixSignal()

	loggerConf, dbConf, appConf, err := config.ReadConfiguration()
	if err != nil {
		logrus.Fatalln(err)
	}

	logger.Init(loggerConf)

	// connect to database
	db := database.NewDB(dbConf)
	err = db.Connect()
	if err != nil {
		logrus.Fatalln(err)
	}

	// create gin app
	app, err := ginApp(db)
	if err != nil {
		logrus.Fatalln(err)
	}

	// create controller
	ctr := controller.New(db, appConf)

	// add routes
	routes.Attach(app, ctr)

	// goroutine for sending calendar reminders to phone
	scheduler := business.NewReminderScheduler(db, &appConf)
	scheduler.Start()

	err = app.Run(":8000")
	if err != nil {
		logrus.Errorln("[main]", err)
	}

}

func ginApp(db *database.DB) (*gin.Engine, error) {
	g := gin.Default()

	store, err := redis.NewStore(10, "tcp", "localhost:6379", "", "", []byte("secret"))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %v", err)
	}

	store.Options(sessions.Options{
		MaxAge:   86400 * 14, // 14 days in seconds
		Path:     "/",
		HttpOnly: true,
	})

	g.SetFuncMap(template.FuncMap{
		"truncate": func(s string, length int) string {
			if len(s) > length {
				return s[:length] + "..."
			}
			return s
		},
		"trim":     strings.TrimSpace,
		"lower":    strings.ToLower,
		"title":    strings.Title,
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
		"divf": func(a, b int) float64 {
			if b == 0 {
				return 0
			}
			return float64(a) / float64(b)
		},
		"mod": func(a, b int) int {
			return a % b
		},
		"add": func(a, b int) int {
			return a + b
		},
		"eq": func(a, b interface{}) bool {
			return a == b
		},
		"ne": func(a, b interface{}) bool {
			return a != b
		},
	})

	g.Use(sessions.Sessions("slavpanel_sessions", store))
	//gob.Register([]models.MetadataEntry{})
	//gob.Register(models.GenParams{})
	g.Use(middleware.SessionMiddleware(db))

	g.StaticFS("/img", gin.Dir("/mnt/mainDrive/aiRelated", true))
	g.Static("/assets", "./assets")
	g.LoadHTMLGlob("views/**/*")

	return g, nil
}

func handleUnixSignal() {
	sigs := make(chan os.Signal, 1)

	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	done := make(chan bool, 1)
	go func() {
		sig := <-sigs
		logrus.Infoln("System signal received:", sig)
		logrus.Fatalln("Service killed")
	}()
	<-done

	logrus.Infoln("Done cleaning. Exiting process")
}

package main

import (
	// "context"
	"database/sql"
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"

	_ "github.com/lib/pq"

	// "gitlab.com/gitlab-org/project-templates/go-micro/proto"

	//"log"

	// proto "gitlab.com/gitlab-org/project-templates/go-micro/proto"
	//"go-micro.dev/v4"
	"strings"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Greeter struct{}

// func (g *Greeter) Hello(ctx context.Context, req *proto.HelloRequest, rsp *proto.HelloResponse) error {
// 	rsp.Greeting = "Hello " + req.Name
// 	return nil
// }

var db *sql.DB
var err error

func main() {
	phase := "init"

	dbConnStr := "postgres://db_user:db_password@db:5432/my_db?sslmode=disable"

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dbConnStr)
		if err != nil {
			log.Error("Failed to connect to db.")
			fmt.Println(err)
			time.Sleep(2 * time.Second)
		} else {
			log.Info("Successfully connected to db.")
			break
		}
	}

	port := flag.String("port", "8080", "ポート番号を指定します")
	ip := flag.String("ip", "0.0.0.0", "IPアドレスを指定します")
	loglevel := flag.String("loglevel", "info", "ログレベルを設定します")
	flag.Parse()
	e := echo.New()
	switch strings.ToLower(*loglevel) {
	case "debug":
		e.Logger.SetLevel(log.DEBUG)
	case "info", "inf":
		e.Logger.SetLevel(log.INFO)
	case "warn", "warning":
		e.Logger.SetLevel(log.WARN)
	case "error", "err":
		e.Logger.SetLevel(log.ERROR)
	case "off":
		e.Logger.SetLevel(log.OFF)
	default:
		e.Logger.SetLevel(log.INFO)
	}

	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{"message": "Hello, World!"})
	})
	e.GET("/alive", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{"status": "alive"})
	})
	e.GET("/ready", func(c echo.Context) error {
		if phase == "init" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "init"})
		} else {
			return c.JSON(http.StatusOK, map[string]interface{}{"status": "ready"})
		}
	})
	e.GET("/metrics", func(c echo.Context) error {
		promhttp.Handler().ServeHTTP(c.Response().Writer, c.Request())
		return nil
	})

	phase = "ready"

	e.Logger.Fatal(e.Start(*ip + ":" + *port))
}

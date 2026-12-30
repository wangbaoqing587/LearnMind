// Wails v2 loopback reverse proxy adapted from the upstream project cmd/desktop/main.go.
package main

import (
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"learnmind/internal/application/service"
	"learnmind/internal/router"
)

func desktopAPIProxy(target *url.URL) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) { r.SetURL(target); r.SetXForwarded(); r.Out.Host = r.In.Host }, FlushInterval: -1}
}

var configureCheck = func(*options.App) {}

func main() {
	app := &options.App{Title: "LearnMind", Width: 1380, Height: 900, MinWidth: 940, MinHeight: 640, BackgroundColour: options.NewRGB(248, 249, 252)}
	usageExport := &UsageExport{choose: runtime.SaveFileDialog}
	app.OnStartup = usageExport.startup
	app.Bind = []interface{}{usageExport}
	configureCheck(app)
	home, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dir := os.Getenv("LEARNMIND_DATA")
	if dir == "" {
		dir = filepath.Join(home, "LearnMind")
	}
	store, err := service.Open(dir)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	store.LocalMail = os.Getenv("LEARNMIND_LOCAL_MAIL") == "1"
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Handler: router.New(store), ReadHeaderTimeout: 10 * time.Second}
	go server.Serve(ln)
	defer server.Close()
	target, _ := url.Parse("http://" + ln.Addr().String())
	app.AssetServer = &assetserver.Options{Handler: desktopAPIProxy(target)}
	if err = wails.Run(app); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"context"
	"flag"
	"learnmind/internal/application/service"
	"learnmind/internal/router"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	source := flag.String("restore", "", "从指定日期备份目录恢复")
	target := flag.String("into", "", "恢复到一个全新目录")
	flag.Parse()
	if *source != "" || *target != "" {
		if *source == "" || *target == "" {
			log.Fatal("请同时指定 -restore 和 -into")
		}
		if err := service.RestoreBackup(*source, *target); err != nil {
			log.Fatal(err)
		}
		log.Print("恢复已完成。请用新目录启动，重设帐号密码并重新配置模型。")
		return
	}
	addr := os.Getenv("LEARNMIND_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8098"
	}
	dir := os.Getenv("LEARNMIND_DATA")
	if dir == "" {
		dir = "data"
	}
	store, e := service.Open(dir)
	if e != nil {
		log.Fatal(e)
	}
	defer store.Close()
	if os.Getenv("LEARNMIND_LOCAL_MAIL") == "1" {
		if !strings.HasPrefix(addr, "127.0.0.1:") {
			log.Fatal("local mail requires loopback")
		}
		log.Print("本机测试模式，验证码直接显示，不可对外提供服务")
		store.LocalMail = true
	}
	server := &http.Server{Addr: addr, Handler: router.New(store), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		<-stop.Done()
		ctx, end := context.WithTimeout(context.Background(), 10*time.Second)
		defer end()
		server.Shutdown(ctx)
	}()
	log.Print("LearnMind http://" + addr)
	if e = server.ListenAndServe(); e != http.ErrServerClosed {
		log.Fatal(e)
	}
}

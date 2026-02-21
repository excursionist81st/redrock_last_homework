package main

import (
	"context"
	"homework/dao"
	"homework/routers"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

func main() {
	if err := dao.Init_userDB(); err != nil {
		hlog.Fatal("初始化user数据库失败: ", err)
	}
	defer dao.Close_UserDB()
	if err := dao.Init_RTDB(); err != nil {
		hlog.Fatal("初始化refresh_token数据库失败: ", err)
	}
	defer dao.Close_RTDB()
	if err := dao.Init_HomeworkDB(); err != nil {
		hlog.Fatal("初始化homework数据库失败: ", err)
	}
	defer dao.Close_HomeworkDB()
	if err := dao.Init_SubmissionDB(); err != nil {
		hlog.Fatal("初始化usubmission数据库失败: ", err)
	}
	defer dao.Close_SubmissionDB()
	h := server.Default(
		server.WithHostPorts(":8888"),
		server.WithMaxRequestBodySize(10*1024*1024),
	)
	routers.InitRouters(h)
	go func() {
		hlog.Info("Hertz 服务器开始监听8888端口")
		if err := h.Run(); err != nil {
			hlog.Fatal("服务器启动失败: ", err)
		}
	}()
	//关闭部分
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT /*Ctrl+C*/, syscall.SIGTERM /*linux常用的终止信号*/)
	<-quit //阻塞,直到通道接受退出信号
	hlog.Info("开始关闭服务器")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); err != nil {
		hlog.Fatal("服务器关闭失败: ", err)
	}
	hlog.Info("服务器已优雅关闭")
}

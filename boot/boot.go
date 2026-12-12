// Copyright (c) 2026 xbt. All rights reserved.
// Godeniter is licensed under the GNU General Public License v3.0 (GPL-3.0).
// See LICENSE file in the project root for full license information.

// Package boot 提供跨平台统一应用引导器，将桌面托盘 (tray)、后台守护 (daemon)、
// 端口冲突预检、macOS .app Bundle 目录修正、计划任务启停与优雅停机整合为单一入口。
package boot

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/xbt/godeniter"
	"github.com/xbt/godeniter/daemon"
	"github.com/xbt/godeniter/tray"
)

// Mode 表示应用启动运行模式。
type Mode string

const (
	// ModeTray 桌面系统托盘 / macOS 状态栏常驻模式。
	ModeTray Mode = "tray"
	// ModeDaemon 控制台调试或后台守护进程管理模式 (console/run/start/stop/restart/status)。
	ModeDaemon Mode = "daemon"
)

// Options 统一引导器配置项。
type Options struct {
	Addr            string                          // 监听地址，如 ":8080" 或 "8080"（默认 ":8080"）
	Title           string                          // 应用名称 / 托盘标题（默认 "Godeniter"）
	Tooltip         string                          // 托盘悬停提示（默认 "<Title> (<Addr>)"）
	Version         string                          // 应用版本号（默认 "v1.0.0"）
	IconBytes       []byte                          // 应用图标二进制字节（.ico / .png）
	IconPath        string                          // 应用图标文件路径（可选）
	AppDir          string                          // 应用工作目录（默认可执行文件目录）
	Menus           []tray.MenuItem                 // 自定义扩展托盘菜单（可选）
	HideConsole     *bool                           // Windows 托盘模式下是否隐藏控制台黑框（默认 true）
	AutoOpenBrowser bool                            // 启动成功后是否自动打开系统默认浏览器
	Daemon          daemon.Config                   // 守护进程配置（Daemon、PIDFile、LogFile）
	BannerFunc      func(port string, ips []string) // 自定义启动横幅回调（为空时使用 godeniter.PrintBanner）
	OnShutdown      func(ctx context.Context)       // 优雅停机扩展钩子（如关闭数据库连接）
	ShutdownTimeout time.Duration                   // 停机超时时间（默认 3 秒）
}

// Prepare 在 main() 最开始调用：锁定主操作系统线程（满足 macOS Cocoa GUI 要求）、
// 修正 macOS .app Bundle 工作目录，并在 Windows GUI 模式下自动附着父级终端控制台。
func Prepare() {
	runtime.LockOSThread()

	if exe, err := os.Executable(); err == nil {
		if strings.Contains(exe, ".app/Contents/MacOS") {
			appDir := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(exe))))
			_ = os.Chdir(appDir)
		}
	}

	tray.AttachConsole()
}

// NormalizeAddr 规范化监听地址，例如 "8080" -> ":8080"，"" -> ":8080"。
func NormalizeAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ":8080"
	}
	if !strings.Contains(addr, ":") {
		return ":" + addr
	}
	return addr
}

// ExtractPort 从监听地址中提取纯端口号字符串，例如 ":8080" -> "8080"。
func ExtractPort(addr string) string {
	addr = NormalizeAddr(addr)
	if idx := strings.LastIndex(addr, ":"); idx >= 0 {
		return addr[idx+1:]
	}
	return addr
}

// ResolveMode 根据命令行参数与目标操作系统判定启动模式。
func ResolveMode(args []string, goos string) Mode {
	cmd := ""
	if len(args) > 1 {
		cmd = strings.ToLower(args[1])
	}

	switch cmd {
	case "tray":
		return ModeTray
	case "console", "run", "start", "stop", "restart", "status":
		return ModeDaemon
	default:
		binName := ""
		if len(args) > 0 {
			binName = strings.ToLower(args[0])
		}
		if strings.Contains(binName, "tray") || goos == "windows" || goos == "darwin" {
			return ModeTray
		}
		return ModeDaemon
	}
}

// LocalIPv4s 返回本机所有有效的局域网 IPv4 地址（过滤回环与链路本地地址）。
func LocalIPv4s() []string {
	var ips []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ips
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ip4 := ipnet.IP.To4(); ip4 != nil {
				ipStr := ip4.String()
				if !strings.HasPrefix(ipStr, "169.254.") {
					ips = append(ips, ipStr)
				}
			}
		}
	}
	return ips
}

// PrintPortConflictTip 打印跨平台端口冲突提示与一键释放命令。
func PrintPortConflictTip(addr string, err error) {
	portNum := ExtractPort(addr)
	fmt.Println("\n" + strings.Repeat("=", 78))
	fmt.Printf("❌ 【端口被占用】服务启动失败: 端口 %s 已被占用！\n", addr)
	fmt.Printf(">> 详细底层错误: %v\n", err)
	fmt.Println(">> 💡 解决方案 (一键释放端口并杀掉冲突进程):")
	if runtime.GOOS == "windows" {
		fmt.Printf("   👉 Windows CMD 终端执行:        for /f \"tokens=5\" %%a in ('netstat -aon ^| findstr :%s') do taskkill /f /pid %%a\n", portNum)
		fmt.Printf("   👉 Windows PowerShell 终端执行:  Stop-Process -Id (Get-NetTCPConnection -LocalPort %s).OwningProcess -Force\n", portNum)
	} else {
		fmt.Printf("   👉 macOS/Linux 终端执行:         kill -9 $(lsof -ti :%s -sTCP:LISTEN)\n", portNum)
	}
	fmt.Printf("   👉 或者修改 config.json 中的端口配置为其它未被占用的端口\n")
	fmt.Println(strings.Repeat("=", 78) + "\n")
}

// Run 统一接管 Godeniter 引擎的启动、托盘/守护路由、计划任务生命周期与优雅停机。
func Run(app *godeniter.Engine, opts Options) error {
	addr := NormalizeAddr(opts.Addr)
	portNum := ExtractPort(addr)

	if opts.Title == "" {
		opts.Title = "Godeniter"
	}
	if opts.Tooltip == "" {
		opts.Tooltip = fmt.Sprintf("%s (%s)", opts.Title, addr)
	}
	if opts.Version == "" {
		opts.Version = "v1.0.0"
	}
	if opts.AppDir == "" {
		opts.AppDir = tray.GetExecutableDir()
	}
	if opts.ShutdownTimeout <= 0 {
		opts.ShutdownTimeout = 3 * time.Second
	}
	if opts.Daemon.PIDFile == "" {
		opts.Daemon.PIDFile = "./app.pid"
	}
	if opts.Daemon.LogFile == "" {
		opts.Daemon.LogFile = "./app.log"
	}

	// 将自定义 BannerFunc 同步到 Engine，保证 console/daemon 模式下也能输出一致的横幅
	if opts.BannerFunc != nil {
		app.BannerFunc = func(listenAddr string) {
			opts.BannerFunc(ExtractPort(listenAddr), LocalIPv4s())
		}
	}

	hideConsole := true
	if opts.HideConsole != nil {
		hideConsole = *opts.HideConsole
	}

	if ResolveMode(os.Args, runtime.GOOS) == ModeTray {
		return runTrayMode(app, addr, portNum, hideConsole, opts)
	}

	if opts.AutoOpenBrowser {
		webURL := "http://127.0.0.1:" + portNum
		go func() {
			time.Sleep(400 * time.Millisecond)
			_ = tray.OpenURL(webURL)
		}()
	}

	err := daemon.Run(app, addr, opts.Daemon)
	if opts.OnShutdown != nil {
		ctx, cancel := context.WithTimeout(context.Background(), opts.ShutdownTimeout)
		defer cancel()
		opts.OnShutdown(ctx)
	}
	return err
}

func runTrayMode(app *godeniter.Engine, addr, portNum string, hideConsole bool, opts Options) error {
	// 1. 同步监听端口并直接复用该 Listener，消除预检后关闭再重绑的竞态窗口
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		PrintPortConflictTip(addr, err)
		os.Exit(1)
	}

	// 2. 打印启动 Banner
	if opts.BannerFunc != nil {
		opts.BannerFunc(portNum, LocalIPv4s())
	} else {
		godeniter.PrintBanner(addr)
	}

	// 3. 记录 PID 文件，便于与 daemon stop / status 统一协同
	if opts.Daemon.PIDFile != "" {
		_ = os.WriteFile(opts.Daemon.PIDFile, []byte(strconv.Itoa(os.Getpid())), 0644)
		defer func() {
			_ = os.Remove(opts.Daemon.PIDFile)
		}()
	}

	// 4. 启动内置 Cron 计划任务引擎（保证托盘模式下定时任务同样生效）
	app.Cron.Start()

	// 5. 异步启动 Web 服务
	srv := &http.Server{Handler: app}
	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
			fmt.Printf(">> [ERROR] Web 服务运行异常: %v\n", serveErr)
		}
	}()

	webURL := "http://127.0.0.1:" + portNum
	if opts.AutoOpenBrowser {
		go func() {
			time.Sleep(350 * time.Millisecond)
			_ = tray.OpenURL(webURL)
		}()
	}

	// 6. 主线程运行跨平台系统托盘事件循环
	return tray.Run(tray.Options{
		Title:       opts.Title,
		Tooltip:     opts.Tooltip,
		IconBytes:   opts.IconBytes,
		IconPath:    opts.IconPath,
		URL:         webURL,
		AppDir:      opts.AppDir,
		Version:     opts.Version,
		Port:        addr,
		Menus:       opts.Menus,
		HideConsole: hideConsole,
		OnExit: func() {
			fmt.Println("\n>> [TRAY] 收到退出指令，正在安全平滑关闭服务...")
			ctx, cancel := context.WithTimeout(context.Background(), opts.ShutdownTimeout)
			defer cancel()
			_ = app.Cron.Stop(ctx)
			_ = srv.Shutdown(ctx)
			if opts.OnShutdown != nil {
				opts.OnShutdown(ctx)
			}
			if opts.Daemon.PIDFile != "" {
				_ = os.Remove(opts.Daemon.PIDFile)
			}
			fmt.Println(">> [TRAY] 服务已成功安全停止。")
		},
	})
}

package main

import (
	"BaiduQRlogin/auth"
	"fmt"
	"log"
	"os/exec"
	"runtime"
)

func main() {
	fmt.Println("=== BaiduQRlogin 百度扫码登录 ===")

	// 1. 获取二维码
	qr, err := auth.GetQR()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("sign:", qr.Sign)
	fmt.Println("二维码地址: https://" + qr.Imgurl)

	// 2. 打开浏览器
	_ = openBrowser("https://" + qr.Imgurl)
	fmt.Println("\n已打开浏览器，请扫码登录\n")

	// 3. 轮询获取v
	v, err := auth.PollStatus(qr.Sign)
	if err != nil {
		log.Fatal(err)
	}

	// 4. GET 请求获取登录信息
	fmt.Println("\n正在获取登录信息...")
	auth.GetLoginInfo(v)
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	case "linux":
		return exec.Command("xdg-open", url).Start()
	default:
		return fmt.Errorf("unsupported os")
	}
}

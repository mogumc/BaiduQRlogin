package main

import (
	"BaiduQRlogin/auth"
	"BaiduQRlogin/utils"
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func main() {
	fmt.Println("=== BaiduQRlogin 百度扫码登录 ===")

	// 1. 获取二维码
	qr, err := auth.GetQR()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("sign:", qr.Sign)
	fmt.Println("二维码地址:", qr.Imgurl)

	// 2. 下载二维码图片并生成白底HTML预览
	htmlPath, err := showQRWithWhiteBG(qr.Imgurl)
	if err != nil {
		log.Fatal("生成预览失败:", err)
	}
	fmt.Println("\n已打开二维码，请扫码登录\n")

	// 3. 轮询获取v
	v, err := auth.PollStatus(qr.Sign)
	if err != nil {
		log.Fatal(err)
	}

	// 4. GET 请求获取登录信息
	fmt.Println("\n正在获取登录信息...")
	auth.GetLoginInfo(v)

	// 5. 等待用户确认后再退出，防止终端信息被刷掉
	fmt.Println("\n=====================================")
	fmt.Println("按回车键退出...")
	waitEnter()

	// 6. 清理临时HTML文件
	_ = os.Remove(htmlPath)
}

// waitEnter 等待用户按回车（支持直接回车，不需要输入内容）
func waitEnter() {
	reader := bufio.NewReader(os.Stdin)
	_, _ = reader.ReadString('\n')
}

// showQRWithWhiteBG 下载二维码图片，生成白底HTML文件并打开浏览器
func showQRWithWhiteBG(imgurl string) (string, error) {
	// 下载图片
	imgData, err := utils.GetWithHeaders("https://"+imgurl, map[string]string{
		"Referer": "https://passport.baidu.com/",
	})
	if err != nil {
		return "", fmt.Errorf("下载二维码失败: %w", err)
	}

	// 写入临时图片文件
	tmpDir := os.TempDir()
	imgFile := filepath.Join(tmpDir, fmt.Sprintf("baidu_qr_%d.png", time.Now().UnixNano()))
	if err := os.WriteFile(imgFile, imgData, 0644); err != nil {
		return "", fmt.Errorf("写入图片失败: %w", err)
	}

	// 生成白底HTML，用 file:// 协议引用本地图片
	absImgPath, _ := filepath.Abs(imgFile)
	imgSrc := "file:///" + filepath.ToSlash(absImgPath)

	html := `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <title>百度扫码登录</title>
  <style>
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body { background: #ffffff; display: flex; justify-content: center; align-items: center; height: 100vh; }
    img { width: 300px; height: 300px; }
  </style>
</head>
<body>
  <img src="` + imgSrc + `" alt="百度二维码" />
</body>
</html>`

	htmlPath := filepath.Join(tmpDir, fmt.Sprintf("baidu_qr_%d.html", time.Now().UnixNano()))
	if err := os.WriteFile(htmlPath, []byte(html), 0644); err != nil {
		return "", fmt.Errorf("写入HTML失败: %w", err)
	}

	// 打开浏览器
	if err := openBrowser("file:///" + filepath.ToSlash(htmlPath)); err != nil {
		return "", err
	}
	return htmlPath, nil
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

package auth

import (
	"BaiduQRlogin/utils"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type QRResp struct {
	Imgurl string `json:"imgurl"`
	Errno  int    `json:"errno"`
	Sign   string `json:"sign"`
	Prompt string `json:"prompt"`
}

type PollResponse struct {
	Errno     int    `json:"errno"`
	ChannelID string `json:"channel_id"`
	ChannelV  string `json:"channel_v"`
}

type ChannelVData struct {
	Status int    `json:"status"`
	V      string `json:"v"`
}

type LoginResult struct {
	ErrInfo struct {
		No  string `json:"no"`
		Msg string `json:"msg"`
	} `json:"errInfo"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Session struct {
			BDUSS   string `json:"bduss"`
			PToken  string `json:"ptoken"`
			SToken  string `json:"stoken"`
			AuthSID string `json:"authsid"`
		} `json:"session"`
		User struct {
			Username    string `json:"username"`
			UserID      string `json:"userId"`
			DisplayName string `json:"displayName"`
		} `json:"user"`
	} `json:"data"`
}

func GetQR() (*QRResp, error) {
	api := "https://passport.baidu.com/v2/api/getqrcode?lp=pc&qrloginfrom=pc"
	headers := map[string]string{"Referer": "https://passport.baidu.com/"}
	bs, err := utils.GetWithHeaders(api, headers)
	if err != nil {
		return nil, err
	}
	var resp QRResp
	_ = json.Unmarshal(bs, &resp)
	return &resp, nil
}

func PollStatus(sign string) (string, error) {
	fmt.Printf("[%s] 等待扫码\n", time.Now().Format("15:04:05"))
	headers := map[string]string{"Referer": "https://passport.baidu.com/"}

	for {
		now := time.Now()
		api := fmt.Sprintf("https://passport.baidu.com/channel/unicast?channel_id=%s", sign)
		resp, err := utils.GetWithHeaders(api, headers)
		cost := time.Since(now).Round(time.Second)

		if err != nil {
			fmt.Printf("[%s] 请求失败：%v\n", time.Now().Format("15:04:05"), err)
			continue
		}

		var pollResp PollResponse
		_ = json.Unmarshal(resp, &pollResp)

		switch pollResp.Errno {
		case 1:
			fmt.Printf("[%s] 等待扫码 (%v)\n", time.Now().Format("15:04:05"), cost)
		case 0:
			var cv ChannelVData
			_ = json.Unmarshal([]byte(pollResp.ChannelV), &cv)

			if cv.Status == 1 {
				fmt.Printf("[%s] 已扫码，请确认登录 (%v)\n", time.Now().Format("15:04:05"), cost)
			}
			if cv.V != "" {
				fmt.Printf("[%s] ✅ 获取登录凭证v成功！\n", time.Now().Format("15:04:05"))
				return cv.V, nil
			}
		}
	}
}

func cleanJSON(s string) string {
	s = strings.ReplaceAll(s, "'", "\"")
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return s
}

func GetLoginInfo(v string) {
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	api := fmt.Sprintf("https://passport.baidu.com/v3/login/main/qrbdusslogin?bduss=%s&qrcode=1&tpl=pp&apiver=v3&tt=%s&traceid=&time=%s&alg=v3&elapsed=1", v, ts, ts)

	headers := map[string]string{
		"Referer": "https://passport.baidu.com/",
	}

	body, err := utils.GetWithHeaders(api, headers)
	if err != nil {
		fmt.Println("请求失败：", err)
		return
	}

	cleaned := cleanJSON(string(body))

	var result LoginResult
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		fmt.Println("\n❌ 解析最终失败：", err)
		return
	}

	// 输出结果
	fmt.Println("\n=====================================")
	fmt.Println("🎉 登录成功！解析完成")
	fmt.Println("=====================================")
	fmt.Println("用户名：", result.Data.User.DisplayName)
	fmt.Println("用户ID：", result.Data.User.UserID)
	fmt.Println("BDUSS：", result.Data.Session.BDUSS)
	fmt.Println("SToken：", result.Data.Session.SToken)
	fmt.Println("PToken：", result.Data.Session.PToken)
}

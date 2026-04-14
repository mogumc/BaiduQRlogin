package qrcode

import (
	"BaiduQRlogin/utils"
	"encoding/json"
)

type QRCodeResponse struct {
	Imgurl string `json:"imgurl"`
	Errno  int    `json:"errno"`
	Sign   string `json:"sign"`
	Prompt string `json:"prompt"`
}

func GetBaiduQRCode() (*QRCodeResponse, error) {
	url := "https://passport.baidu.com/v2/api/getqrcode?lp=pc&qrloginfrom=pc"
	body, err := utils.GetWithHeaders(url, map[string]string{})
	if err != nil {
		return nil, err
	}

	var resp QRCodeResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

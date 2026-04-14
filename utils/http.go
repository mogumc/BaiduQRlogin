package utils

import (
	"io"
	"net/http"
	"time"
)

var client = &http.Client{
	Timeout: 35 * time.Second, // 百度单次轮询超时时间35秒
	Transport: &http.Transport{
		DisableKeepAlives: false,
	},
}

func GetWithHeaders(url string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

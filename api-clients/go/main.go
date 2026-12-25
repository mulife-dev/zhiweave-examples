package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	baseURL := strings.TrimRight(os.Getenv("ZHIWEAVE_BASE_URL"), "/")
	serviceKey := os.Getenv("ZHIWEAVE_SERVICE_KEY")
	operation := os.Getenv("ZHIWEAVE_OPERATION")
	apiKey := os.Getenv("ZHIWEAVE_API_KEY")
	if baseURL == "" || serviceKey == "" || operation == "" || apiKey == "" {
		fmt.Fprintln(os.Stderr, "请设置 ZHIWEAVE_BASE_URL、ZHIWEAVE_SERVICE_KEY、ZHIWEAVE_OPERATION 和 ZHIWEAVE_API_KEY")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/api/v1/gateway/services/%s/%s", baseURL, serviceKey, operation)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "构造请求失败: %v\n", err)
		os.Exit(1)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "ApiKey "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "调用服务失败: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取响应失败: %v\n", err)
		os.Exit(1)
	}
	if resp.StatusCode >= 400 {
		fmt.Fprintf(os.Stderr, "HTTP %d: %s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}
	fmt.Println(string(body))
}

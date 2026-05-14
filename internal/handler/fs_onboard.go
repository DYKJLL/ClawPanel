package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhaoxinyi02/ClawPanel/internal/config"
)

// Device Flow 三步（逆向自飞书 accounts API）
// 端点: accounts.feishu.cn（非 open.feishu.cn）

const (
	feishuAccountsBase = "https://accounts.feishu.cn"
	feishuOpenBase     = "https://open.feishu.cn"
	deviceFlowPath     = "/oauth/v1/app/registration"
)

// FeishuOnboardStartRequest /start 接口请求体
type FeishuOnboardStartRequest struct {
	Domain string `json:"domain"` // "feishu" 或 "lark"，默认 feishu
}

// FeishuOnboardPollRequest /poll 接口请求体
type FeishuOnboardPollRequest struct {
	Domain     string `json:"domain"`
	DeviceCode string `json:"device_code"`
}

// FeishuOnboardStartResponse /start 返回
type FeishuOnboardStartResponse struct {
	DeviceCode      string `json:"device_code"`
	VerificationURI string `json:"verification_uri"`
	Interval        int    `json:"interval"`
	ExpireIn        int    `json:"expire_in"`
}

// FeishuOnboardPollResponse /poll 返回
type FeishuOnboardPollResponse struct {
	AppID              string `json:"app_id"`
	AppSecret          string `json:"app_secret"`
	PermissionsApplied bool   `json:"permissions_applied"`
	PermissionError    string `json:"permission_error,omitempty"`
	Error              string `json:"error,omitempty"`
	Status             string `json:"status,omitempty"`
}

// accounts base URL
func feishuAccountsBaseURL(domain string) string {
	if domain == "lark" {
		return "https://accounts.larksuite.com"
	}
	return feishuAccountsBase
}

// open platform base URL
func feishuOpenBaseURL(domain string) string {
	if domain == "lark" {
		return "https://open.larksuite.com"
	}
	return feishuOpenBase
}

// 通用 POST 请求到 Device Flow 端点（x-www-form-urlencoded）
func feishuDeviceFlowPost(domain string, formData map[string]string) (map[string]interface{}, error) {
	base := feishuAccountsBaseURL(domain)
	endpoint := base + deviceFlowPath

	data := url.Values{}
	for k, v := range formData {
		data.Set(k, v)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %s", string(body))
	}
	return result, nil
}

// 获取 app_access_token（用于调用飞书 Open Platform API）
func getFeishuAppAccessToken(appID, appSecret, domain string) (string, error) {
	base := feishuOpenBaseURL(domain)
	endpoint := base + "/open-apis/auth/v3/app_access_token/internal"

	data := url.Values{}
	data.Set("app_id", appID)
	data.Set("app_secret", appSecret)

	req, err := http.NewRequest("POST", endpoint, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析 token 响应失败: %s", string(body))
	}

	if code, ok := result["code"].(float64); ok && code != 0 {
		return "", fmt.Errorf("获取 app_access_token 失败: code=%v msg=%v", code, result["msg"])
	}

	token, _ := result["app_access_token"].(string)
	if token == "" {
		return "", fmt.Errorf("响应中无 app_access_token: %s", string(body))
	}
	return token, nil
}

// 验证 token 是否有效（通过 Open Platform API）
func applyFeishuPermissions(appAccessToken, domain string) error {
	base := feishuOpenBaseURL(domain)
	checkEndpoint := base + "/open-apis/application/v6/applications/me"

	req, err := http.NewRequest("GET", checkEndpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+appAccessToken)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		return nil // token 有效，权限 OK
	}

	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("权限验证失败: status=%d body=%s", resp.StatusCode, string(body))
}

// 自动保存飞书凭证到 openclaw.json
func saveFsChannelConfig(cfg *config.Config, appID, appSecret string) error {
	ocConfig, err := cfg.ReadOpenClawJSON()
	if err != nil {
		return fmt.Errorf("读取 openclaw.json 失败: %w", err)
	}

	if ocConfig == nil {
		ocConfig = make(map[string]interface{})
	}

	channels, ok := ocConfig["channels"].(map[string]interface{})
	if !ok || channels == nil {
		channels = make(map[string]interface{})
		ocConfig["channels"] = channels
	}

	fsConfig := map[string]interface{}{
		"appId":               appID,
		"appSecret":           appSecret,
		"enabled":             true,
		"streamingEnabled":    true,
		"groupStreaming":      false,
		"streamingThrottleMs": 300,
		"groupResponseMode":   "mention_only",
		"abortKeywords":       []string{"停止", "算了", "不用了", "取消", "stop", "cancel", "abort", "halt"},
		"emojiAnimation": map[string]interface{}{
			"enabled":    true,
			"preset":     "yellowFace",
			"intervalMs": 400,
			"style":      "sequential",
		},
		"messages": map[string]interface{}{
			"visibleReplies": "automatic",
			"groupChat": map[string]interface{}{
				"visibleReplies": "automatic",
			},
		},
	}
	channels["fs"] = fsConfig

	// 注意：不再写入 plugins.entries.fs，避免干扰 OpenClaw bundled plugin loader 的配置读取
	// fs 插件配置统一从 channels.fs 读取

	if err := cfg.WriteOpenClawJSON(ocConfig); err != nil {
		return fmt.Errorf("写入 openclaw.json 失败: %w", err)
	}

	return nil
}

// FeishuOnboardStart Device Flow Step 1（init）+ Step 2（begin）
// POST /openclaw/fs/onboard/start
func FeishuOnboardStart(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req FeishuOnboardStartRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			req.Domain = "feishu"
		}
		if req.Domain == "" {
			req.Domain = "feishu"
		}

		// Step 1: init（握手）
		_, err := feishuDeviceFlowPost(req.Domain, map[string]string{"action": "init"})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("init 失败: %v", err)})
			return
		}

		// Step 2: begin（启动 Device Flow）
		beginData, err := feishuDeviceFlowPost(req.Domain, map[string]string{
			"action":            "begin",
			"archetype":         "PersonalAgent",
			"auth_method":       "client_secret",
			"request_user_info": "open_id",
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("begin 失败: %v", err)})
			return
		}

		deviceCode, ok := beginData["device_code"].(string)
		if !ok || deviceCode == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("begin 未返回 device_code: %v", beginData)})
			return
		}

		interval := 5
		if v, ok := beginData["interval"].(float64); ok {
			interval = int(v)
		}
		expireIn := 600
		if v, ok := beginData["expire_in"].(float64); ok {
			expireIn = int(v)
		}

		verificationURI, _ := beginData["verification_uri_complete"].(string)

		c.JSON(http.StatusOK, FeishuOnboardStartResponse{
			DeviceCode:      deviceCode,
			VerificationURI: verificationURI,
			Interval:        interval,
			ExpireIn:        expireIn,
		})
	}
}

// FeishuOnboardPoll Device Flow Step 3（poll）+ 自动保存配置 + 自动申请权限
// POST /openclaw/fs/onboard/poll
func FeishuOnboardPoll(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req FeishuOnboardPollRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		if req.Domain == "" {
			req.Domain = "feishu"
		}

		pollData, err := feishuDeviceFlowPost(req.Domain, map[string]string{
			"action":      "poll",
			"device_code": req.DeviceCode,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("poll 失败: %v", err)})
			return
		}

		// 尝试多种可能的字段名
		clientID, _ := pollData["client_id"].(string)
		clientSecret, _ := pollData["client_secret"].(string)
		if clientID == "" || clientSecret == "" {
			clientID, _ = pollData["app_id"].(string)
			clientSecret, _ = pollData["app_secret"].(string)
		}

		if clientID != "" && clientSecret != "" {
			// ===== 自动保存到 openclaw.json =====
			if err := saveFsChannelConfig(cfg, clientID, clientSecret); err != nil {
				c.JSON(http.StatusOK, FeishuOnboardPollResponse{
					AppID:              clientID,
					AppSecret:          clientSecret,
					PermissionsApplied: false,
					PermissionError:    "保存配置失败: " + err.Error(),
					Error:              "config_save_failed",
					Status:             "配置获取成功，但保存失败: " + err.Error(),
				})
				return
			}

			// ===== 尝试验证飞书权限 =====
			permApplied := false
			permErr := ""
			token, err := getFeishuAppAccessToken(clientID, clientSecret, req.Domain)
			if err != nil {
				permErr = "获取访问令牌失败: " + err.Error()
			} else {
				if err := applyFeishuPermissions(token, req.Domain); err != nil {
					permErr = err.Error()
				} else {
					permApplied = true
				}
			}

			c.JSON(http.StatusOK, FeishuOnboardPollResponse{
				AppID:              clientID,
				AppSecret:          clientSecret,
				PermissionsApplied: permApplied,
				PermissionError:    permErr,
			})
			return
		}

		// 未获取到凭证：根据错误类型决定行为
		errMsg, _ := pollData["error"].(string)
		if errMsg == "authorization_pending" || errMsg == "pending" {
			// 用户还没扫码/确认，继续等待（前端会继续轮询，不显示错误）
			c.JSON(http.StatusOK, FeishuOnboardPollResponse{
				Error:  "authorization_pending",
				Status: "authorization_pending",
			})
			return
		}
		if errMsg == "" {
			errMsg = "unknown_error"
		}
		c.JSON(http.StatusOK, FeishuOnboardPollResponse{
			Error:  errMsg,
			Status: errMsg,
		})
	}
}

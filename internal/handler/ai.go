package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ModelHealthCheck 模型健康检查
func ModelHealthCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			BaseURL string `json:"baseUrl"`
			APIKey  string `json:"apiKey"`
			APIType string `json:"apiType"`
			ModelID string `json:"modelId"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "参数错误"})
			return
		}
		if req.BaseURL == "" || req.APIKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "baseUrl and apiKey required"})
			return
		}

		testModel := req.ModelID
		if testModel == "" {
			testModel = "gpt-4o"
		}

		baseURL := strings.TrimRight(req.BaseURL, "/")
		var url string
		var body []byte
		headers := map[string]string{"Content-Type": "application/json"}

		switch req.APIType {
		case "anthropic", "anthropic-messages":
			headers["x-api-key"] = req.APIKey
			headers["anthropic-version"] = "2023-06-01"
			url = baseURL + "/messages"
			body, _ = json.Marshal(map[string]interface{}{
				"model": testModel, "max_tokens": 5,
				"messages": []map[string]string{{"role": "user", "content": "hi"}},
			})
		case "google-genai", "google-generative-ai":
			url = fmt.Sprintf("%s/models/%s:generateContent?key=%s", baseURL, testModel, req.APIKey)
			body, _ = json.Marshal(map[string]interface{}{
				"contents":         []map[string]interface{}{{"parts": []map[string]string{{"text": "hi"}}}},
				"generationConfig": map[string]int{"maxOutputTokens": 5},
			})
		default:
			headers["Authorization"] = "Bearer " + req.APIKey
			url = baseURL + "/chat/completions"
			body, _ = json.Marshal(map[string]interface{}{
				"model": testModel, "max_tokens": 5,
				"messages": []map[string]string{{"role": "user", "content": "hi"}},
			})
		}

		client := &http.Client{Timeout: 15 * time.Second}
		httpReq, _ := http.NewRequest("POST", url, bytes.NewReader(body))
		for k, v := range headers {
			httpReq.Header.Set(k, v)
		}

		start := time.Now()
		resp, err := client.Do(httpReq)
		latency := time.Since(start).Milliseconds()
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"ok": true, "healthy": false, "error": err.Error()})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			c.JSON(http.StatusOK, gin.H{"ok": true, "healthy": true, "status": resp.StatusCode, "latencyMs": latency})
		} else {
			respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			var data map[string]interface{}
			json.Unmarshal(respBody, &data)
			errMsg := ""
			if e, ok := data["error"].(map[string]interface{}); ok {
				errMsg, _ = e["message"].(string)
			}
			if errMsg == "" {
				if m, ok := data["message"].(string); ok {
					errMsg = m
				}
			}
			if errMsg == "" {
				errMsg = string(respBody)
				if len(errMsg) > 200 {
					errMsg = errMsg[:200]
				}
			}
			c.JSON(http.StatusOK, gin.H{"ok": true, "healthy": false, "status": resp.StatusCode, "error": errMsg})
		}
	}
}

// getAnthropicCompatibleModels 根据 baseUrl 识别平台，返回对应的模型列表
// Anthropic 兼容 API 不支持 /models 端点
func getAnthropicCompatibleModels(baseURL string) []map[string]string {
	// MiniMax
	if strings.Contains(baseURL, "minimaxi.com") || strings.Contains(baseURL, "minimax-portal") {
		return []map[string]string{
			{"id": "MiniMax-M2.7", "name": "MiniMax-M2.7"},
			{"id": "MiniMax-M2.7-highspeed", "name": "MiniMax-M2.7 高速版"},
			{"id": "MiniMax-M2.5", "name": "MiniMax-M2.5"},
			{"id": "MiniMax-M2.5-highspeed", "name": "MiniMax-M2.5 高速版"},
			{"id": "abab6.5s-chat", "name": "ABAB 6.5S"},
			{"id": "abab6-chat", "name": "ABAB 6"},
		}
	}

	// 火山方舟 (Volcengine Ark)
	if strings.Contains(baseURL, "volces.com") || strings.Contains(baseURL, "ark.cn-beijing") {
		return []map[string]string{
			// Doubao 系列
			{"id": "doubao-pro-32k", "name": "Doubao Pro 32K"},
			{"id": "doubao-pro-128k", "name": "Doubao Pro 128K"},
			{"id": "doubao-pro-256k", "name": "Doubao Pro 256K"},
			{"id": "doubao-lite-32k", "name": "Doubao Lite 32K"},
			{"id": "doubao-lite-128k", "name": "Doubao Lite 128K"},
			// DeepSeek
			{"id": "deepseek-v3", "name": "DeepSeek V3"},
			{"id": "deepseek-r1", "name": "DeepSeek R1"},
		}
	}

	// Moonshot / Kimi
	if strings.Contains(baseURL, "moonshot.ai") {
		return []map[string]string{
			{"id": "moonshot-v1-8k", "name": "Moonshot V1 8K"},
			{"id": "moonshot-v1-32k", "name": "Moonshot V1 32K"},
			{"id": "moonshot-v1-128k", "name": "Moonshot V1 128K"},
			{"id": "moonshot-v1-auto", "name": "Moonshot V1 Auto"},
		}
	}

	// 腾讯混元 (Hunyuan)
	if strings.Contains(baseURL, "hunyuan.cloud.tencent.com") {
		return []map[string]string{
			{"id": "hunyuan-pro", "name": "混元 Pro"},
			{"id": "hunyuan-standard", "name": "混元 Standard"},
			{"id": "hunyuan-lite", "name": "混元 Lite"},
			{"id": "hunyuan-vision", "name": "混元 Vision"},
		}
	}

	// 讯飞星火 (Spark)
	if strings.Contains(baseURL, "xf-yun.com") || strings.Contains(baseURL, "spark-api") {
		return []map[string]string{
			{"id": "spark-pro", "name": "星火 Pro"},
			{"id": "spark-pro-128k", "name": "星火 Pro 128K"},
			{"id": "spark-max", "name": "星火 Max"},
			{"id": "spark-lite", "name": "星火 Lite"},
			{"id": "spark-4.0 Ultra", "name": "星火 4.0 Ultra"},
		}
	}

	// Ollama (本地模型)
	if strings.Contains(baseURL, "ollama") || strings.Contains(baseURL, "localhost:11434") {
		return []map[string]string{
			{"id": "llama3.3:70b", "name": "Llama 3.3 70B"},
			{"id": "llama3.2:3b", "name": "Llama 3.2 3B"},
			{"id": "qwen2.5:72b", "name": "Qwen 2.5 72B"},
			{"id": "qwen2.5:32b", "name": "Qwen 2.5 32B"},
			{"id": "qwen2.5:14b", "name": "Qwen 2.5 14B"},
			{"id": "qwen2.5:7b", "name": "Qwen 2.5 7B"},
			{"id": "deepseek-r1:70b", "name": "DeepSeek R1 70B"},
			{"id": "deepseek-r1:32b", "name": "DeepSeek R1 32B"},
			{"id": "mistral:7b", "name": "Mistral 7B"},
			{"id": "codellama:34b", "name": "Code Llama 34B"},
		}
	}

	// 默认返回 Claude 模型（如果是原生 Anthropic API）
	if strings.Contains(baseURL, "anthropic.com") {
		return []map[string]string{
			{"id": "claude-opus-4-20250514", "name": "Claude Opus 4"},
			{"id": "claude-sonnet-4-20250514", "name": "Claude Sonnet 4"},
			{"id": "claude-3-5-sonnet-latest", "name": "Claude 3.5 Sonnet"},
			{"id": "claude-3-opus-latest", "name": "Claude 3 Opus"},
			{"id": "claude-3-sonnet-latest", "name": "Claude 3 Sonnet"},
			{"id": "claude-3-haiku-latest", "name": "Claude 3 Haiku"},
		}
	}

	// 未知平台，返回通用列表
	return []map[string]string{
		{"id": "unknown-model", "name": "Unknown Model (请手动输入)"},
	}
}

// ListModels 获取模型列表
func ListModels() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			BaseURL string `json:"baseUrl"`
			APIKey  string `json:"apiKey"`
			APIType string `json:"apiType"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "参数错误"})
			return
		}
		if req.BaseURL == "" || req.APIKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "baseUrl and apiKey required"})
			return
		}

		baseURL := strings.TrimRight(req.BaseURL, "/")
		headers := map[string]string{}

		// 根据 baseUrl 识别平台，返回对应模型列表
		// Anthropic 兼容 API 和 Ollama 不支持 /models 端点，需要根据平台返回对应模型
		if req.APIType == "anthropic" || req.APIType == "anthropic-messages" || req.APIType == "ollama" ||
			strings.Contains(baseURL, "minimaxi.com") || strings.Contains(baseURL, "minimax-portal") ||
			strings.Contains(baseURL, "ollama") {
			models := getAnthropicCompatibleModels(baseURL)
			c.JSON(http.StatusOK, gin.H{"ok": true, "models": models})
			return
		}

		// Google GenAI 不支持列出模型，返回预设列表
		if req.APIType == "google-genai" || req.APIType == "google-generative-ai" {
			c.JSON(http.StatusOK, gin.H{
				"ok": true,
				"models": []map[string]string{
					{"id": "gemini-2.0-flash-exp", "name": "Gemini 2.0 Flash"},
					{"id": "gemini-2.0-pro-exp", "name": "Gemini 2.0 Pro"},
					{"id": "gemini-1.5-pro", "name": "Gemini 1.5 Pro"},
					{"id": "gemini-1.5-flash", "name": "Gemini 1.5 Flash"},
					{"id": "gemini-1.5-flash-8b", "name": "Gemini 1.5 Flash 8B"},
					{"id": "gemini-pro", "name": "Gemini Pro"},
					{"id": "gemini-pro-vision", "name": "Gemini Pro Vision"},
				},
			})
			return
		}

		// OpenAI Codex 使用 OpenAI 的模型
		if req.APIType == "openai-codex-responses" {
			c.JSON(http.StatusOK, gin.H{
				"ok": true,
				"models": []map[string]string{
					{"id": "gpt-4o", "name": "GPT-4o"},
					{"id": "gpt-4o-mini", "name": "GPT-4o Mini"},
					{"id": "o1-preview", "name": "o1 Preview"},
					{"id": "o1-mini", "name": "o1 Mini"},
					{"id": "gpt-4-turbo", "name": "GPT-4 Turbo"},
					{"id": "gpt-3.5-turbo", "name": "GPT-3.5 Turbo"},
				},
			})
			return
		}

		// OpenAI 兼容格式 - 先尝试调用 /models 端点
		url := baseURL + "/models"

		client := &http.Client{Timeout: 15 * time.Second}
		httpReq, _ := http.NewRequest("GET", url, nil)
		for k, v := range headers {
			httpReq.Header.Set(k, v)
		}

		start := time.Now()
		resp, err := client.Do(httpReq)
		latency := time.Since(start).Milliseconds()
		if err != nil {
			// API 调用失败，返回对应平台的预设模型列表
			fallbackModels := getOpenAICompatibleModels(baseURL)
			c.JSON(http.StatusOK, gin.H{"ok": true, "models": fallbackModels, "error": err.Error(), "fallback": true})
			return
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 400 {
			// API 返回错误，返回对应平台的预设模型列表
			fallbackModels := getOpenAICompatibleModels(baseURL)
			c.JSON(http.StatusOK, gin.H{"ok": true, "models": fallbackModels, "error": string(respBody), "fallback": true})
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal(respBody, &data); err != nil {
			// JSON 解析失败，返回对应平台的预设模型列表
			fallbackModels := getOpenAICompatibleModels(baseURL)
			c.JSON(http.StatusOK, gin.H{"ok": true, "models": fallbackModels, "error": "Invalid response", "fallback": true})
			return
		}

		// 解析模型列表
		var models []map[string]string
		if object, ok := data["object"].(string); ok && object == "list" {
			if rawModels, ok := data["data"].([]interface{}); ok {
				for _, m := range rawModels {
					if model, ok := m.(map[string]interface{}); ok {
						id, _ := model["id"].(string)
						if id != "" {
							models = append(models, map[string]string{
								"id":   id,
								"name": id,
							})
						}
					}
				}
			}
		}

		if models == nil || len(models) == 0 {
			// API 返回空列表，使用预设模型列表
			fallbackModels := getOpenAICompatibleModels(baseURL)
			c.JSON(http.StatusOK, gin.H{"ok": true, "models": fallbackModels, "fallback": true})
			return
		}

		c.JSON(http.StatusOK, gin.H{"ok": true, "models": models, "latencyMs": latency})
	}
}

// getOpenAICompatibleModels 根据 baseUrl 识别 OpenAI 兼容平台，返回对应的模型列表
func getOpenAICompatibleModels(baseURL string) []map[string]string {
	// DeepSeek
	if strings.Contains(baseURL, "deepseek.com") {
		return []map[string]string{
			{"id": "deepseek-chat", "name": "DeepSeek Chat"},
			{"id": "deepseek-reasoner", "name": "DeepSeek Reasoner (R1)"},
			{"id": "deepseek-coder", "name": "DeepSeek Coder"},
		}
	}

	// 硅基流动 (SiliconFlow)
	if strings.Contains(baseURL, "siliconflow.cn") {
		return []map[string]string{
			// DeepSeek 系列
			{"id": "deepseek-ai/DeepSeek-V3", "name": "DeepSeek V3"},
			{"id": "deepseek-ai/DeepSeek-R1", "name": "DeepSeek R1"},
			// Qwen 系列
			{"id": "Qwen/Qwen2.5-72B-Instruct", "name": "Qwen 2.5 72B"},
			{"id": "Qwen/Qwen2.5-32B-Instruct", "name": "Qwen 2.5 32B"},
			{"id": "Qwen/Qwen2.5-14B-Instruct", "name": "Qwen 2.5 14B"},
			{"id": "Qwen/Qwen2.5-7B-Instruct", "name": "Qwen 2.5 7B"},
			// GLM 系列
			{"id": "THUDM/glm-4-9b-chat", "name": "GLM-4 9B"},
			{"id": "THUDM/glm-4-72b-chat", "name": "GLM-4 72B"},
			// Llama
			{"id": "meta-llama/Llama-3.3-70B-Instruct", "name": "Llama 3.3 70B"},
			{"id": "meta-llama/Llama-3.1-8B-Instruct", "name": "Llama 3.1 8B"},
			// Mistral
			{"id": "mistralai/Mistral-7B-Instruct-v0.3", "name": "Mistral 7B"},
			// 其他
			{"id": "Pro/Qwen/Qwen2.5-72B-Instruct", "name": "Qwen 2.5 72B Pro"},
		}
	}

	// 零一万物 (Yi)
	if strings.Contains(baseURL, "lingyiwanwu.com") || strings.Contains(baseURL, "yi.ai") {
		return []map[string]string{
			{"id": "yi-large", "name": "Yi Large"},
			{"id": "yi-medium", "name": "Yi Medium"},
			{"id": "yi-small", "name": "Yi Small"},
			{"id": "yi-vision", "name": "Yi Vision"},
		}
	}

	// 智谱清言 (Zhipu / BigModel)
	if strings.Contains(baseURL, "bigmodel.cn") || strings.Contains(baseURL, "zhipuai.cn") {
		return []map[string]string{
			{"id": "glm-4-plus", "name": "GLM-4 Plus"},
			{"id": "glm-4", "name": "GLM-4"},
			{"id": "glm-4-flash", "name": "GLM-4 Flash"},
			{"id": "glm-4v-plus", "name": "GLM-4V Plus"},
			{"id": "glm-4v", "name": "GLM-4V"},
		}
	}

	// 通义千问 (DashScope)
	if strings.Contains(baseURL, "dashscope.aliyuncs.com") || strings.Contains(baseURL, "dashscope.com") {
		return []map[string]string{
			{"id": "qwen-max", "name": "Qwen Max"},
			{"id": "qwen-plus", "name": "Qwen Plus"},
			{"id": "qwen-turbo", "name": "Qwen Turbo"},
			{"id": "qwen-max-long", "name": "Qwen Max Long"},
			{"id": "qwen-vl-max", "name": "Qwen VL Max"},
			{"id": "qwen-vl-plus", "name": "Qwen VL Plus"},
			{"id": "qwen-coder-plus", "name": "Qwen Coder Plus"},
			{"id": "qwen-coder", "name": "Qwen Coder"},
		}
	}

	// 火山方舟 (Volcengine Ark) - OpenAI 兼容端点
	if strings.Contains(baseURL, "volces.com") || strings.Contains(baseURL, "ark.cn-beijing") {
		return []map[string]string{
			{"id": "doubao-pro-32k", "name": "Doubao Pro 32K"},
			{"id": "doubao-pro-128k", "name": "Doubao Pro 128K"},
			{"id": "doubao-pro-256k", "name": "Doubao Pro 256K"},
			{"id": "doubao-lite-32k", "name": "Doubao Lite 32K"},
			{"id": "doubao-lite-128k", "name": "Doubao Lite 128K"},
			{"id": "deepseek-v3", "name": "DeepSeek V3"},
			{"id": "deepseek-r1", "name": "DeepSeek R1"},
		}
	}

	// Moonshot / Kimi - OpenAI 兼容端点
	if strings.Contains(baseURL, "moonshot.ai") {
		return []map[string]string{
			{"id": "moonshot-v1-8k", "name": "Moonshot V1 8K"},
			{"id": "moonshot-v1-32k", "name": "Moonshot V1 32K"},
			{"id": "moonshot-v1-128k", "name": "Moonshot V1 128K"},
			{"id": "moonshot-v1-auto", "name": "Moonshot V1 Auto"},
		}
	}

	// OpenAI
	if strings.Contains(baseURL, "api.openai.com") {
		return []map[string]string{
			{"id": "gpt-4o", "name": "GPT-4o"},
			{"id": "gpt-4o-mini", "name": "GPT-4o Mini"},
			{"id": "o1-preview", "name": "o1 Preview"},
			{"id": "o1-mini", "name": "o1 Mini"},
			{"id": "gpt-4-turbo", "name": "GPT-4 Turbo"},
			{"id": "gpt-4", "name": "GPT-4"},
			{"id": "gpt-3.5-turbo", "name": "GPT-3.5 Turbo"},
		}
	}

	// Groq
	if strings.Contains(baseURL, "groq.com") {
		return []map[string]string{
			{"id": "llama-3.3-70b-versatile", "name": "Llama 3.3 70B"},
			{"id": "llama-3.1-70b-versatile", "name": "Llama 3.1 70B"},
			{"id": "llama-3.1-8b-instant", "name": "Llama 3.1 8B"},
			{"id": "mixtral-8x7b-32768", "name": "Mixtral 8x7B"},
			{"id": "gemma2-9b-it", "name": "Gemma 2 9B"},
		}
	}

	// Mistral
	if strings.Contains(baseURL, "mistral.ai") {
		return []map[string]string{
			{"id": "mistral-large-latest", "name": "Mistral Large"},
			{"id": "mistral-medium-latest", "name": "Mistral Medium"},
			{"id": "mistral-small-latest", "name": "Mistral Small"},
			{"id": "codestral-latest", "name": "Codestral"},
		}
	}

	// Cerebras
	if strings.Contains(baseURL, "cerebras.ai") {
		return []map[string]string{
			{"id": "llama-4-scout-17b-16e-instruct", "name": "Llama 4 Scout"},
			{"id": "qwen-3-coder-480b", "name": "Qwen 3 Coder 480B"},
			{"id": "qwen-3-235b-a22b-instruct-2507", "name": "Qwen 3 235B"},
		}
	}

	// OpenRouter
	if strings.Contains(baseURL, "openrouter.ai") {
		return []map[string]string{
			{"id": "anthropic/claude-sonnet-4", "name": "Claude Sonnet 4"},
			{"id": "anthropic/claude-3.5-sonnet", "name": "Claude 3.5 Sonnet"},
			{"id": "openai/gpt-4o", "name": "GPT-4o"},
			{"id": "openai/gpt-4o-mini", "name": "GPT-4o Mini"},
			{"id": "google/gemini-pro-1.5", "name": "Gemini Pro 1.5"},
			{"id": "meta-llama/llama-3.3-70b-instruct", "name": "Llama 3.3 70B"},
			{"id": "deepseek/deepseek-chat-v3-0324", "name": "DeepSeek V3"},
			{"id": "deepseek/deepseek-r1", "name": "DeepSeek R1"},
		}
	}

	// xAI (Grok)
	if strings.Contains(baseURL, "x.ai") {
		return []map[string]string{
			{"id": "grok-4", "name": "Grok 4"},
			{"id": "grok-4-fast", "name": "Grok 4 Fast"},
			{"id": "grok-3", "name": "Grok 3"},
			{"id": "grok-3-fast", "name": "Grok 3 Fast"},
			{"id": "grok-2", "name": "Grok 2"},
			{"id": "grok-beta", "name": "Grok Beta"},
		}
	}

	// Ollama (本地模型)
	if strings.Contains(baseURL, "ollama") || strings.Contains(baseURL, "localhost:11434") {
		return []map[string]string{
			{"id": "llama3.3:70b", "name": "Llama 3.3 70B"},
			{"id": "llama3.2:3b", "name": "Llama 3.2 3B"},
			{"id": "qwen2.5:72b", "name": "Qwen 2.5 72B"},
			{"id": "qwen2.5:32b", "name": "Qwen 2.5 32B"},
			{"id": "qwen2.5:14b", "name": "Qwen 2.5 14B"},
			{"id": "qwen2.5:7b", "name": "Qwen 2.5 7B"},
			{"id": "deepseek-r1:70b", "name": "DeepSeek R1 70B"},
			{"id": "deepseek-r1:32b", "name": "DeepSeek R1 32B"},
			{"id": "mistral:7b", "name": "Mistral 7B"},
			{"id": "codellama:34b", "name": "Code Llama 34B"},
		}
	}

	// 未知平台，返回通用列表
	return []map[string]string{
		{"id": "unknown-model", "name": "Unknown Model (请手动输入)"},
	}
}


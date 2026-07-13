package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"opsdoctor/internal/config"
)

type Client struct {
	cfg config.AIConfig
}

func NewClient(cfg config.AIConfig) *Client {
	return &Client{cfg: cfg}
}

// Request payloads
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIMessage = Message

type openAIChatRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
}

type openAIChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	Messages  []anthropicMessage `json:"messages"`
	MaxTokens int                `json:"max_tokens"`
}

type anthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

func (c *Client) Analyze(ctx context.Context, systemPrompt string, userPrompt string) (string, error) {
	messages := []openAIMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}
	return c.Chat(ctx, messages)
}

func (c *Client) Chat(ctx context.Context, messages []openAIMessage) (string, error) {
	if !c.cfg.Enabled {
		return "", errors.New("AI analysis is disabled in configuration. Enable it in config.yaml")
	}

	timeout := time.Duration(c.cfg.TimeoutMs) * time.Millisecond
	if timeout == 0 {
		timeout = 120 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	switch c.cfg.Provider {
	case "gemini":
		return c.queryGeminiFromMessages(ctx, messages)
	case "anthropic", "claude":
		return c.queryAnthropicFromMessages(ctx, messages)
	case "openai", "chatgpt", "deepseek", "glm", "ollama", "custom":
		return c.queryOpenAICompatibleFromMessages(ctx, messages)
	default:
		return "", fmt.Errorf("unsupported AI provider: %s", c.cfg.Provider)
	}
}

func (c *Client) queryOpenAICompatible(ctx context.Context, system string, user string) (string, error) {
	url := c.cfg.BaseURL
	if url == "" || url == "http://localhost:11434/v1" {
		// Use official endpoint for known providers, fallback to Ollama for custom/ollama
		switch c.cfg.Provider {
		case "openai", "chatgpt":
			url = "https://api.openai.com/v1"
		case "deepseek":
			url = "https://api.deepseek.com/v1"
		case "glm":
			url = "https://open.bigmodel.cn/api/paas/v4"
		default:
			url = "http://localhost:11434/v1"
		}
	}
	url = fmt.Sprintf("%s/chat/completions", strings.TrimSuffix(url, "/"))

	model := c.cfg.Model
	if model == "" {
		switch c.cfg.Provider {
		case "openai", "chatgpt":
			model = "gpt-4o"
		case "deepseek":
			model = "deepseek-chat"
		case "glm":
			model = "GLM-4.5-Flash"
		case "gemini":
			model = "gemini-2.0-flash"
		case "claude":
			model = "claude-sonnet-4-20250514"
		default:
			model = "llama3"
		}
	}

	reqPayload := openAIChatRequest{
		Model: model,
		Messages: []openAIMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	}

	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.cfg.APIKey))
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBytes))
	}

	var chatResp openAIChatResponse
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return "", err
	}

	if len(chatResp.Choices) == 0 {
		return "", errors.New("empty response choices from AI provider")
	}

	return chatResp.Choices[0].Message.Content, nil
}

func (c *Client) queryGemini(ctx context.Context, system string, user string) (string, error) {
	apiKey := c.cfg.APIKey
	if apiKey == "" {
		return "", errors.New("Gemini API key is required")
	}

	model := c.cfg.Model
	if model == "" {
		model = "gemini-1.5-flash"
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)

	fullPrompt := fmt.Sprintf("%s\n\nUser request:\n%s", system, user)
	reqPayload := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{Text: fullPrompt},
				},
			},
		},
	}

	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Gemini API failed with status %d: %s", resp.StatusCode, string(respBytes))
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
		return "", err
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty response content from Gemini API")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}

func (c *Client) queryAnthropic(ctx context.Context, system string, user string) (string, error) {
	apiKey := c.cfg.APIKey
	if apiKey == "" {
		return "", errors.New("Anthropic API key is required")
	}

	model := c.cfg.Model
	if model == "" {
		model = "claude-3-haiku-20240307"
	}

	url := "https://api.anthropic.com/v1/messages"

	reqPayload := anthropicRequest{
		Model: model,
		Messages: []anthropicMessage{
			{Role: "user", Content: fmt.Sprintf("%s\n\n%s", system, user)},
		},
		MaxTokens: 1024,
	}

	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Anthropic API failed with status %d: %s", resp.StatusCode, string(respBytes))
	}

	var anthropicResp anthropicResponse
	if err := json.Unmarshal(respBytes, &anthropicResp); err != nil {
		return "", err
	}

	if len(anthropicResp.Content) == 0 {
		return "", errors.New("empty response content from Anthropic API")
	}

	return anthropicResp.Content[0].Text, nil
}

func (c *Client) queryOpenAICompatibleFromMessages(ctx context.Context, messages []openAIMessage) (string, error) {
	url := c.cfg.BaseURL
	if url == "" || url == "http://localhost:11434/v1" {
		switch c.cfg.Provider {
		case "openai", "chatgpt":
			url = "https://api.openai.com/v1"
		case "deepseek":
			url = "https://api.deepseek.com/v1"
		case "glm":
			url = "https://open.bigmodel.cn/api/paas/v4"
		default:
			url = "http://localhost:11434/v1"
		}
	}
	url = fmt.Sprintf("%s/chat/completions", strings.TrimSuffix(url, "/"))

	model := c.cfg.Model
	if model == "" {
		switch c.cfg.Provider {
		case "openai", "chatgpt":
			model = "gpt-4o"
		case "deepseek":
			model = "deepseek-chat"
		case "glm":
			model = "GLM-4.5-Flash"
		default:
			model = "llama3"
		}
	}

	reqPayload := openAIChatRequest{
		Model:    model,
		Messages: messages,
	}

	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.cfg.APIKey))
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBytes))
	}

	var chatResp openAIChatResponse
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return "", err
	}

	if len(chatResp.Choices) == 0 {
		return "", errors.New("empty response choices from AI provider")
	}

	return chatResp.Choices[0].Message.Content, nil
}

func (c *Client) queryGeminiFromMessages(ctx context.Context, messages []openAIMessage) (string, error) {
	apiKey := c.cfg.APIKey
	if apiKey == "" {
		return "", errors.New("Gemini API key is required")
	}

	model := c.cfg.Model
	if model == "" {
		model = "gemini-2.0-flash"
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)

	var contents []geminiContent
	for _, m := range messages {
		if m.Role == "system" {
			continue
		}
		contents = append(contents, geminiContent{
			Parts: []geminiPart{{Text: m.Content}},
		})
	}

	reqPayload := geminiRequest{Contents: contents}
	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Gemini API failed with status %d: %s", resp.StatusCode, string(respBytes))
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
		return "", err
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty response content from Gemini API")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}

func (c *Client) queryAnthropicFromMessages(ctx context.Context, messages []openAIMessage) (string, error) {
	apiKey := c.cfg.APIKey
	if apiKey == "" {
		return "", errors.New("Anthropic API key is required")
	}

	model := c.cfg.Model
	if model == "" {
		model = "claude-sonnet-4-20250514"
	}

	var systemPrompt string
	var anthropicMsgs []anthropicMessage
	for _, m := range messages {
		if m.Role == "system" {
			systemPrompt = m.Content
		} else {
			anthropicMsgs = append(anthropicMsgs, anthropicMessage{Role: m.Role, Content: m.Content})
		}
	}

	if len(anthropicMsgs) == 0 {
		return "", errors.New("no user messages")
	}

	url := "https://api.anthropic.com/v1/messages"
	reqPayload := anthropicRequest{
		Model:     model,
		Messages:  anthropicMsgs,
		MaxTokens: 4096,
	}

	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	if systemPrompt != "" {
		req.Header.Set("anthropic-system", systemPrompt)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Anthropic API failed with status %d: %s", resp.StatusCode, string(respBytes))
	}

	var anthropicResp anthropicResponse
	if err := json.Unmarshal(respBytes, &anthropicResp); err != nil {
		return "", err
	}

	if len(anthropicResp.Content) == 0 {
		return "", errors.New("empty response content from Anthropic API")
	}

	return anthropicResp.Content[0].Text, nil
}

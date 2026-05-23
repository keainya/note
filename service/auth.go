package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/keainya/service_temp/config"
)

// AuthLogin GET /api/auth/login —— 重定向到 OAuth 授权页
func AuthLogin(c *gin.Context) {
	cfg := config.AppConfig

	state := generateState()
	session := sessions.Default(c)
	session.Set("oauth_state", state)
	if err := session.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Code: 9000, Msg: "服务器错误"})
		return
	}

	authURL := fmt.Sprintf("%s?response_type=code&client_id=%s&redirect_uri=%s&state=%s",
		cfg.OAuth.AuthURL,
		cfg.OAuth.ClientID,
		url.QueryEscape(cfg.OAuth.RedirectURI),
		state,
	)

	c.Redirect(http.StatusFound, authURL)
}

// AuthCallback GET /api/auth/callback —— 处理 OAuth 回调
func AuthCallback(c *gin.Context) {
	cfg := config.AppConfig

	code := c.Query("code")
	state := c.Query("state")
	if code == "" {
		c.JSON(http.StatusBadRequest, Response{Code: 3004, Msg: "缺少授权码"})
		return
	}

	// 校验 state 防 CSRF
	session := sessions.Default(c)
	savedState := session.Get("oauth_state")
	if savedState == nil || savedState.(string) != state {
		c.JSON(http.StatusUnauthorized, Response{Code: 2001, Msg: "state 校验失败"})
		return
	}

	// 用 code 换 token
	tokenResp, err := exchangeToken(cfg, code)
	if err != nil {
		c.JSON(http.StatusUnauthorized, Response{Code: 2001, Msg: "换取 token 失败: " + err.Error()})
		return
	}

	// 用 access_token 获取用户信息
	userInfo, err := fetchUserInfo(cfg, tokenResp.AccessToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, Response{Code: 2001, Msg: "获取用户信息失败: " + err.Error()})
		return
	}

	// 设置 session
	session.Set("user_id", userInfo.Sub)
	session.Set("username", userInfo.Username)
	session.Set("access_token", tokenResp.AccessToken)
	session.Set("refresh_token", tokenResp.RefreshToken)
	session.Delete("oauth_state")
	if err := session.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Code: 9000, Msg: "会话保存失败"})
		return
	}

	c.Redirect(http.StatusFound, "/")
}

// AuthLogout POST /api/auth/logout
func AuthLogout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.JSON(http.StatusOK, Response{Code: 0, Msg: "已登出"})
}

// AuthMe GET /api/auth/me —— 获取当前用户信息
func AuthMe(c *gin.Context) {
	c.JSON(http.StatusOK, Response{Code: 0, Msg: "ok", Data: gin.H{
		"id":       c.GetString("user_id"),
		"username": c.GetString("username"),
	}})
}

// ---- 内部辅助 ----

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

type userInfoResponse struct {
	Sub      string `json:"sub"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

func exchangeToken(cfg *config.Config, code string) (*tokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", cfg.OAuth.RedirectURI)
	data.Set("client_id", cfg.OAuth.ClientID)
	data.Set("client_secret", cfg.OAuth.ClientSecret)

	resp, err := http.PostForm(cfg.OAuth.TokenURL, data)
	if err != nil {
		return nil, fmt.Errorf("请求 token 端点失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token 端点返回 %d: %s", resp.StatusCode, string(body))
	}

	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("解析 token 响应失败: %w", err)
	}
	return &tr, nil
}

func fetchUserInfo(cfg *config.Config, accessToken string) (*userInfoResponse, error) {
	req, err := http.NewRequest("GET", cfg.OAuth.UserinfoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 userinfo 失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取 userinfo 响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo 端点返回 %d: %s", resp.StatusCode, string(body))
	}

	var ui userInfoResponse
	if err := json.Unmarshal(body, &ui); err != nil {
		return nil, fmt.Errorf("解析 userinfo 响应失败: %w", err)
	}
	return &ui, nil
}

func generateState() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

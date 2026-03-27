package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go-admin/models"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/uploads") || strings.HasPrefix(path, "/log/") {
			c.Next()
			return
		}

		var bodyCopy []byte
		if c.Request.Body != nil {
			bodyCopy, _ = c.GetRawData()
			c.Request.Body = ioNopCloser{bytes.NewBuffer(bodyCopy)}
		}

		c.Next()

		method := path
		if c.Request.URL.RawQuery != "" {
			method = method + "?" + c.Request.URL.RawQuery
		}
		detailMap := map[string]any{
			"path":       path,
			"query":      c.Request.URL.RawQuery,
			"body":       string(bodyCopy),
			"status":     c.Writer.Status(),
			"user_agent": c.Request.UserAgent(),
		}
		detailJSON, _ := json.Marshal(detailMap)

		_ = models.DB.Create(&models.SysLog{
			IP:        normalizeIP(c.ClientIP()),
			Status:    c.Writer.Status(),
			Action:    c.Request.Method,
			Method:    method,
			Cost:      time.Since(start).Milliseconds(),
			Browser:   normalizeBrowser(c.Request.UserAgent()),
			VisitedAt: time.Now().Format("2006-01-02 15:04:05"),
			Detail:    string(detailJSON),
		}).Error
	}
}

type ioNopCloser struct{ *bytes.Buffer }

func (ioNopCloser) Close() error { return nil }

func normalizeIP(ip string) string {
	if ip == "127.0.0.1" || ip == "::1" || strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "172.") {
		return "内网地址"
	}
	if ip == "" {
		return "未知IP"
	}
	return ip
}

func normalizeBrowser(ua string) string {
	platform := "Unknown"
	browser := "Unknown"
	if strings.Contains(ua, "Windows") {
		platform = "Windows"
	} else if strings.Contains(ua, "Macintosh") {
		platform = "MacOS"
	} else if strings.Contains(ua, "Linux") {
		platform = "Linux"
	}
	if strings.Contains(ua, "Chrome") {
		browser = "Chrome"
	} else if strings.Contains(ua, "Safari") {
		browser = "Safari"
	} else if strings.Contains(ua, "Firefox") {
		browser = "Firefox"
	}
	return fmt.Sprintf("%s_%s", platform, browser)
}

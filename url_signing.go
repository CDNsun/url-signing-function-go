package main

import (
	"crypto/md5"
	"encoding/base64"
	"strings"
)

// GenerateSignedUrl produces a signed URL (or path) compatible with ngx_http_secure_link_module.
// outputType: URL, PATH, HLS_URL, HLS_PATH.
func GenerateSignedUrl(scheme, cdnDomain, filePath, secretKey, expiryTimestamp, clientIp, outputType string) (string, error) {
	if scheme == "" || cdnDomain == "" || filePath == "" || secretKey == "" {
		return "", &ErrInvalidArgs{Msg: "All arguments scheme, cdnDomain, filePath, secretKey must be non-empty."}
	}

	// NOTE: We adhere to ngx_secure_link_module hashing strategy
	// Ref: http://nginx.org/en/docs/http/ngx_http_secure_link_module.html#secure_link

	// 1. Setup Token Key
	// 1.1 Append leading slash if missing
	if !strings.HasPrefix(filePath, "/") {
		filePath = "/" + filePath
	}
	// 1.2 Extract uri, ignore arguments
	if idx := strings.Index(filePath, "?"); idx >= 0 {
		filePath = filePath[:idx]
	}
	// 1.3 Formulate the token key
	tokenKey := expiryTimestamp + filePath + secretKey + clientIp

	// 2. Generate token (raw MD5, base64, then replace + / =)
	hash := md5.Sum([]byte(tokenKey))
	token := base64.StdEncoding.EncodeToString(hash[:])
	token = strings.ReplaceAll(token, "+", "-")
	token = strings.ReplaceAll(token, "/", "_")
	token = strings.TrimRight(token, "=")

	expirySet := expiryTimestamp != ""

	// 3. Generate output based on type
	switch strings.ToUpper(outputType) {
	case "PATH":
		pathStr := filePath + "?secure=" + token
		if expirySet {
			pathStr += "&expires=" + expiryTimestamp
		}
		if clientIp != "" {
			pathStr += "&ip=" + clientIp
		}
		return pathStr, nil

	case "HLS_URL":
		hlsUrlStr := scheme + "://" + cdnDomain + "/secure=" + token
		if expirySet {
			hlsUrlStr += "&expires=" + expiryTimestamp
		}
		if clientIp != "" {
			hlsUrlStr += "&ip=" + clientIp
		}
		hlsUrlStr += filePath
		return hlsUrlStr, nil

	case "HLS_PATH":
		hlsPathStr := "/secure=" + token
		if expirySet {
			hlsPathStr += "&expires=" + expiryTimestamp
		}
		if clientIp != "" {
			hlsPathStr += "&ip=" + clientIp
		}
		hlsPathStr += filePath
		return hlsPathStr, nil

	case "URL", "":
	default:
		urlStr := scheme + "://" + cdnDomain + filePath + "?secure=" + token
		if expirySet {
			urlStr += "&expires=" + expiryTimestamp
		}
		if clientIp != "" {
			urlStr += "&ip=" + clientIp
		}
		return urlStr, nil
	}

	// URL (default)
	urlStr := scheme + "://" + cdnDomain + filePath + "?secure=" + token
	if expirySet {
		urlStr += "&expires=" + expiryTimestamp
	}
	if clientIp != "" {
		urlStr += "&ip=" + clientIp
	}
	return urlStr, nil
}

type ErrInvalidArgs struct {
	Msg string
}

func (e *ErrInvalidArgs) Error() string {
	return e.Msg
}

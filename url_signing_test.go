package main

import (
	"testing"
)

func TestGenerateSignedUrl(t *testing.T) {
	tests := []struct {
		name     string
		scheme   string
		domain   string
		path     string
		key      string
		expires  string
		ip       string
		outType  string
		expected string
	}{
		{
			name:     "Token with expiration time",
			scheme:   "https",
			domain:   "cdn.mycompany.com",
			path:     "/images/photo.jpg",
			key:      "jfXNDdkOp2",
			expires:  "2524647600",
			ip:       "",
			outType:  "URL",
			expected: "https://cdn.mycompany.com/images/photo.jpg?secure=2pyoHHAAMh6nuyUG_udsrQ&expires=2524647600",
		},
		{
			name:     "Token with expiration time and IP",
			scheme:   "https",
			domain:   "cdn.mycompany.com",
			path:     "/images/photo.jpg",
			key:      "jfXNDdkOp2",
			expires:  "2524647600",
			ip:       "1.2.3.4",
			outType:  "URL",
			expected: "https://cdn.mycompany.com/images/photo.jpg?secure=SV784v0XUxSqcR9iHgC83w&expires=2524647600&ip=1.2.3.4",
		},
		{
			name:     "Token without expiration time or IP",
			scheme:   "https",
			domain:   "cdn.mycompany.com",
			path:     "/images/photo.jpg",
			key:      "jfXNDdkOp2",
			expires:  "",
			ip:       "",
			outType:  "URL",
			expected: "https://cdn.mycompany.com/images/photo.jpg?secure=2s8dEHLINBQiTO_wVWFkxQ",
		},
		{
			name:     "Token with expiration time for HLS URL",
			scheme:   "https",
			domain:   "cdn.mycompany.com",
			path:     "/live/mystream.m3u8",
			key:      "jfXNDdkOp2",
			expires:  "2524647600",
			ip:       "",
			outType:  "HLS_URL",
			expected: "https://cdn.mycompany.com/secure=CXITd76v_DDnSmAvgOXzAg&expires=2524647600/live/mystream.m3u8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateSignedUrl(tt.scheme, tt.domain, tt.path, tt.key, tt.expires, tt.ip, tt.outType)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.expected {
				t.Errorf("GenerateSignedUrl() = %q, want %q", got, tt.expected)
			}
		})
	}
}

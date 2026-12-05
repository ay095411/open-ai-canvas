package storage

import (
	"errors"
	"strings"
	"testing"

	"yingce/backend/internal/kernel"
)

// Endpoint 的 URL/出站校验属于可修正的输入错误，必须返回业务错误；
// 若原样透出 outbound.BadRequestError，handler 会把它当成未知错误报 500。
func TestValidateStorageEndpointReturnsAppError(t *testing.T) {
	cases := []struct {
		name     string
		endpoint string
		want     []string
	}{
		{name: "不是完整地址", endpoint: "not-a-url", want: []string{"外部服务地址无效"}},
		{name: "不支持的协议", endpoint: "ftp://s3.example.com", want: []string{"只支持 http/https"}},
		{
			name:     "命中出站拦截",
			endpoint: "https://127.0.0.1:9000",
			want:     []string{"不允许访问", "CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS"},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := ValidateStorageEndpoint(testCase.endpoint)
			if err == nil {
				t.Fatalf("expected %q to be rejected", testCase.endpoint)
			}
			var appErr *kernel.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("error type = %T, want *kernel.AppError (err = %v)", err, err)
			}
			if appErr.Status != 400 {
				t.Fatalf("status = %d, want 400", appErr.Status)
			}
			for _, want := range testCase.want {
				if !strings.Contains(appErr.Error(), want) {
					t.Fatalf("message = %q, want substring %q", appErr.Error(), want)
				}
			}
		})
	}
}

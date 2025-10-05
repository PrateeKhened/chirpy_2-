package auth

import (
	"net/http"
	"testing"
)

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		want    string
		wantErr bool
	}{
		{
			name:    "Valid Token",
			headers: http.Header{"Authorization": {"Bearer my-token"}},
			want:    "my-token",
			wantErr: false,
		},
		{
			name:    "No Authorization Header",
			headers: http.Header{},
			want:    "",
			wantErr: true,
		},
		{
			name:    "Empty Authorization Header",
			headers: http.Header{"Authorization": {""}},
			want:    "",
			wantErr: true,
		},
		{
			name:    "Malformed Authorization Header",
			headers: http.Header{"Authorization": {"my-token"}},
			want:    "my-token",
			wantErr: false,
		},
		{
			name:    "Empty Token",
			headers: http.Header{"Authorization": {"Bearer "}},
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetBearerToken(tt.headers)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBearerToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GetBearerToken() = %v, want %v", got, tt.want)
			}
		})
	}
}

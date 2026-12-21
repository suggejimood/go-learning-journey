package nethttp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

func FetchStatus(ctx context.Context, client *http.Client, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("istek oluşturulamadı: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("istek başarısız: %w", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode, nil
}

func GetJSON(ctx context.Context, client *http.Client, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("istek oluşturulamadı: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("istek başarısız: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("beklenmeyen durum kodu: %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"time"
	"v2ray-tool/internal/parser"
)

type Source struct {
	Name    string
	Type    string // "numbered" — Sub1..Sub9, "single" — один файл
	BaseURL string
	Count   int // для numbered
}

var defaultSources = []Source{
	{
		Name:    "barry-far",
		Type:    "numbered",
		BaseURL: "https://raw.githubusercontent.com/barry-far/V2ray-config/main",
		Count:   9,
	},
	{
		Name:    "mahdibland",
		Type:    "single",
		BaseURL: "https://raw.githubusercontent.com/mahdibland/V2RayAggregator/master/Eternity.txt",
	},
	{
		Name:    "yebekhe-PSG",
		Type:    "single",
		BaseURL: "https://raw.githubusercontent.com/itsyebekhe/PSG/main/subscriptions/xray/base64/mix",
	},
}

const (
	// barry-far/V2Ray-Configs — обновляется каждые 8 часов
	baseURL     = "https://raw.githubusercontent.com/barry-far/V2ray-config/main"
	subCount    = 9
	httpTimeout = 15 * time.Second
)

type Fetcher struct {
	client *http.Client
}

func New() *Fetcher {
	return &Fetcher{
		client: &http.Client{Timeout: httpTimeout},
	}
}

// FetchAll скачивает все Sub1.txt...Sub9.txt и возвращает все серверы
func (f *Fetcher) FetchAll() ([]*parser.Server, error) {
	var all []*parser.Server
	for _, source := range defaultSources {
		if source.Type == "numbered" {
			for i := 1; i <= source.Count; i++ {
				url := fmt.Sprintf("%s/Sub%d.txt", source.BaseURL, i)
				servers, err := f.fetchOne(url)
				if err != nil {
					// Не падаем если один файл недоступен
					fmt.Printf("  ⚠️  Sub%d.txt: %v\n", i, err)
					continue
				}
				fmt.Printf("  ✅ Sub%d.txt: %d серверов\n", i, len(servers))
				all = append(all, servers...)
			}
		} else {
			servers, err := f.fetchOne(source.BaseURL) // используем BaseURL напрямую
			if err != nil {
				fmt.Printf("  ⚠️  %s: %v\n", source.Name, err)
				continue
			}
			fmt.Printf("  ✅ %s: %d серверов\n", source.Name, len(servers))
			all = append(all, servers...)
		}
	}

	return all, nil
}

func (f *Fetcher) fetchOne(url string) ([]*parser.Server, error) {
	resp, err := f.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения: %w", err)
	}

	servers, err := parser.ParseSubscription(data)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга: %w", err)
	}

	return servers, nil
}

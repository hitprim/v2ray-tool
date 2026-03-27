package parser

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type Protocol string

const (
	Vmess  Protocol = "vmess"
	Vless  Protocol = "vless"
	Trojan Protocol = "trojan"
)

// Server — унифицированное представление сервера любого протокола
type Server struct {
	Protocol Protocol
	Name     string
	Address  string
	Port     int
	UUID     string
	Network  string // tcp, ws, grpc
	TLS      bool
	Raw      string // оригинальная ссылка
}

// vmessConfig — JSON внутри vmess:// ссылки
type vmessConfig struct {
	Name    string      `json:"ps"`
	Address string      `json:"add"`
	Port    interface{} `json:"port"` // бывает string или int
	UUID    string      `json:"id"`
	Network string      `json:"net"`
	TLS     string      `json:"tls"`
}

// ParseLink разбирает одну ссылку vmess:// или vless://
func ParseLink(raw string) (*Server, error) {
	raw = strings.TrimSpace(raw)

	switch {
	case strings.HasPrefix(raw, "vmess://"):
		return parseVmess(raw)
	case strings.HasPrefix(raw, "vless://"):
		return parseVless(raw)
	case strings.HasPrefix(raw, "trojan://"):
		return parseTrojan(raw)
	default:
		return nil, fmt.Errorf("неизвестный протокол: %s", raw[:min(20, len(raw))])
	}
}

func parseVmess(raw string) (*Server, error) {
	// vmess://base64(json)
	encoded := strings.TrimPrefix(raw, "vmess://")

	// base64 может быть без паддинга
	encoded = padBase64(encoded)

	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("ошибка декодирования vmess: %w", err)
	}

	var cfg vmessConfig
	if err := json.Unmarshal(decoded, &cfg); err != nil {
		return nil, fmt.Errorf("ошибка парсинга vmess JSON: %w", err)
	}

	port := 0
	switch v := cfg.Port.(type) {
	case float64:
		port = int(v)
	case string:
		fmt.Sscanf(v, "%d", &port)
	}

	return &Server{
		Protocol: Vmess,
		Name:     cfg.Name,
		Address:  cfg.Address,
		Port:     port,
		UUID:     cfg.UUID,
		Network:  cfg.Network,
		TLS:      cfg.TLS == "tls",
		Raw:      raw,
	}, nil
}

func parseVless(raw string) (*Server, error) {
	// vless://uuid@host:port?params#name
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга vless URL: %w", err)
	}

	port := 0
	fmt.Sscanf(u.Port(), "%d", &port)

	params := u.Query()
	network := params.Get("type")
	if network == "" {
		network = "tcp"
	}

	return &Server{
		Protocol: Vless,
		Name:     u.Fragment,
		Address:  u.Hostname(),
		Port:     port,
		UUID:     u.User.Username(),
		Network:  network,
		TLS:      params.Get("security") == "tls" || params.Get("security") == "reality",
		Raw:      raw,
	}, nil
}

func parseTrojan(raw string) (*Server, error) {
	// trojan://password@host:port?params#name
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга trojan URL: %w", err)
	}

	port := 0
	fmt.Sscanf(u.Port(), "%d", &port)

	return &Server{
		Protocol: Trojan,
		Name:     u.Fragment,
		Address:  u.Hostname(),
		Port:     port,
		UUID:     u.User.Username(),
		Network:  "tcp",
		TLS:      true,
		Raw:      raw,
	}, nil
}

// ParseSubscription декодирует base64-файл подписки и возвращает список серверов
func ParseSubscription(data []byte) ([]*Server, error) {
	// Файл подписки — это base64 от списка ссылок разделённых \n
	decoded, err := base64.StdEncoding.DecodeString(padBase64(string(data)))
	if err != nil {
		// Может быть уже в plaintext
		decoded = data
	}

	lines := strings.Split(strings.TrimSpace(string(decoded)), "\n")

	var servers []*Server
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		srv, err := ParseLink(line)
		if err != nil {
			continue // пропускаем нераспарсенные
		}
		servers = append(servers, srv)
	}

	return servers, nil
}

func padBase64(s string) string {
	switch len(s) % 4 {
	case 2:
		return s + "=="
	case 3:
		return s + "="
	}
	return s
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"v2ray-tool/internal/parser"
)

// V2RayConfig — полный конфиг V2Ray для клиента
type V2RayConfig struct {
	Log       logConfig        `json:"log"`
	Inbounds  []inboundConfig  `json:"inbounds"`
	Outbounds []outboundConfig `json:"outbounds"`
	DNS       dnsConfig        `json:"dns"`
	Routing   routingConfig    `json:"routing"`
}

type logConfig struct {
	Level string `json:"loglevel"`
}

type inboundConfig struct {
	Tag      string          `json:"tag"`
	Port     int             `json:"port"`
	Listen   string          `json:"listen"`
	Protocol string          `json:"protocol"`
	Settings json.RawMessage `json:"settings"`
}

type outboundConfig struct {
	Tag            string          `json:"tag"`
	Protocol       string          `json:"protocol"`
	Settings       json.RawMessage `json:"settings"`
	StreamSettings *streamSettings `json:"streamSettings,omitempty"`
}

type streamSettings struct {
	Network    string      `json:"network"`
	Security   string      `json:"security,omitempty"`
	WSSettings *wsSettings `json:"wsSettings,omitempty"`
}

type wsSettings struct {
	Path    string            `json:"path"`
	Headers map[string]string `json:"headers"`
}

type dnsConfig struct {
	Servers []string `json:"servers"`
}

type routingConfig struct {
	DomainStrategy string        `json:"domainStrategy"`
	Rules          []routingRule `json:"rules"`
}

type routingRule struct {
	Type        string   `json:"type"`
	OutboundTag string   `json:"outboundTag"`
	IP          []string `json:"ip,omitempty"`
	Domain      []string `json:"domain,omitempty"`
}

// Generate создаёт V2Ray конфиг из Server и сохраняет в файл
func Generate(srv *parser.Server, outputPath string) error {
	cfg, err := buildConfig(srv)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка сериализации: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("ошибка создания директории: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("ошибка записи файла: %w", err)
	}

	return nil
}

func buildConfig(srv *parser.Server) (*V2RayConfig, error) {
	// Входящий SOCKS5 прокси на localhost:10808
	socksSettings, _ := json.Marshal(map[string]interface{}{
		"auth": "noauth",
		"udp":  true,
	})

	// Входящий HTTP прокси на localhost:10809
	httpSettings, _ := json.Marshal(map[string]interface{}{})

	outbound, err := buildOutbound(srv)
	if err != nil {
		return nil, err
	}

	return &V2RayConfig{
		Log: logConfig{Level: "warning"},
		Inbounds: []inboundConfig{
			{
				Tag:      "socks",
				Port:     10808,
				Listen:   "127.0.0.1",
				Protocol: "socks",
				Settings: socksSettings,
			},
			{
				Tag:      "http",
				Port:     10809,
				Listen:   "127.0.0.1",
				Protocol: "http",
				Settings: httpSettings,
			},
		},
		Outbounds: []outboundConfig{
			outbound,
			{
				Tag:      "direct",
				Protocol: "freedom",
				Settings: json.RawMessage(`{}`),
			},
			{
				Tag:      "block",
				Protocol: "blackhole",
				Settings: json.RawMessage(`{}`),
			},
		},
		DNS: dnsConfig{
			Servers: []string{"8.8.8.8", "1.1.1.1", "localhost"},
		},
		Routing: routingConfig{
			DomainStrategy: "IPIfNonMatch",
			Rules: []routingRule{
				{
					Type:        "field",
					OutboundTag: "direct",
					IP:          []string{"geoip:private", "geoip:ru"},
				},
			},
		},
	}, nil
}

func buildOutbound(srv *parser.Server) (outboundConfig, error) {
	switch srv.Protocol {
	case parser.Vmess:
		return buildVmessOutbound(srv)
	case parser.Vless:
		return buildVlessOutbound(srv)
	case parser.Trojan:
		return buildTrojanOutbound(srv)
	default:
		return outboundConfig{}, fmt.Errorf("неизвестный протокол: %s", srv.Protocol)
	}
}

func buildVmessOutbound(srv *parser.Server) (outboundConfig, error) {
	settings, _ := json.Marshal(map[string]interface{}{
		"vnext": []map[string]interface{}{
			{
				"address": srv.Address,
				"port":    srv.Port,
				"users": []map[string]interface{}{
					{
						"id":       srv.UUID,
						"alterId":  0,
						"security": "auto",
					},
				},
			},
		},
	})

	out := outboundConfig{
		Tag:            "proxy",
		Protocol:       "vmess",
		Settings:       settings,
		StreamSettings: buildStreamSettings(srv),
	}
	return out, nil
}

func buildVlessOutbound(srv *parser.Server) (outboundConfig, error) {
	settings, _ := json.Marshal(map[string]interface{}{
		"vnext": []map[string]interface{}{
			{
				"address": srv.Address,
				"port":    srv.Port,
				"users": []map[string]interface{}{
					{
						"id":         srv.UUID,
						"encryption": "none",
					},
				},
			},
		},
	})

	out := outboundConfig{
		Tag:            "proxy",
		Protocol:       "vless",
		Settings:       settings,
		StreamSettings: buildStreamSettings(srv),
	}
	return out, nil
}

func buildTrojanOutbound(srv *parser.Server) (outboundConfig, error) {
	settings, _ := json.Marshal(map[string]interface{}{
		"servers": []map[string]interface{}{
			{
				"address":  srv.Address,
				"port":     srv.Port,
				"password": srv.UUID,
			},
		},
	})

	security := "none"
	if srv.TLS {
		security = "tls"
	}

	out := outboundConfig{
		Tag:      "proxy",
		Protocol: "trojan",
		Settings: settings,
		StreamSettings: &streamSettings{
			Network:  "tcp",
			Security: security,
		},
	}
	return out, nil
}

func buildStreamSettings(srv *parser.Server) *streamSettings {
	ss := &streamSettings{
		Network: srv.Network,
	}

	if srv.TLS {
		ss.Security = "tls"
	}

	if srv.Network == "ws" {
		ss.WSSettings = &wsSettings{
			Path:    "/",
			Headers: map[string]string{"Host": srv.Address},
		}
	}

	return ss
}

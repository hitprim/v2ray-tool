package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"v2ray-tool/internal/vps"

	"sort"
	"time"
	"v2ray-tool/internal/checker"
	"v2ray-tool/internal/config"
	"v2ray-tool/internal/fetcher"
	"v2ray-tool/internal/parser"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx          context.Context
	checkedRaws  []string
	checkedInfos []*ServerInfo
	ticker       *time.Ticker
}

type ServerInfo struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	Alive       bool   `json:"alive"`
	Latency     int64  `json:"latency_ms"`
	TLS         bool   `json:"tls"`
	UUID        string `json:"uuid"`
	Network     string `json:"network"`
	Security    int    `json:"security"`
	TLSVerified bool   `json:"tls_verified"`
	Raw         string `json:"raw"`
	Flag        string `json:"flag"`
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	checker.InitGeoIP("DB1.BIN")

	a.startAutoUpdate(8)
}

func (a *App) FetchAndCheck() []*ServerInfo {
	fmt.Println("Начинаем FetchAndCheck")
	fetch := fetcher.New()

	servers, _ := fetch.FetchAll()
	serverInfos := make([]*ServerInfo, 0, len(servers))
	servInfo := checker.CheckAll(servers, time.Duration(5)*time.Second)
	fmt.Println("Проверено:", len(servInfo))

	for _, server := range servInfo {
		if !server.Alive {
			continue
		}
		serverInfos = append(serverInfos, &ServerInfo{
			Name:     server.Server.Name,
			Address:  server.Server.Address,
			Port:     server.Server.Port,
			Protocol: string(server.Server.Protocol),
			Alive:    server.Alive,
			Latency:  server.Latency.Milliseconds(),
			TLS:      server.Server.TLS,
			UUID:     server.Server.UUID,
			Network:  server.Server.Network,
			Security: checker.SecurityScore(server.Server),
			Raw:      server.Server.Raw,
			Flag:     checker.GetCountryCode(server.Server.Address),
		})
		a.checkedRaws = append(a.checkedRaws, server.Server.Raw)

	}
	a.checkedInfos = serverInfos

	fmt.Println("После цикла:", len(serverInfos))
	sort.Slice(serverInfos, func(i, j int) bool {
		return serverInfos[i].Latency < serverInfos[j].Latency
	})
	fmt.Println("После сортировки:", len(serverInfos))

	go func() {
		for _, info := range serverInfos {
			if info.TLS {
				if checker.CheckTLSCert(info.Address, info.Port) {
					info.Security += 10
					info.TLSVerified = true
				} else {
					info.TLSVerified = false
				}
				runtime.EventsEmit(a.ctx, "security-updated", info)
			}
		}
	}()
	fmt.Println("Возвращаем:", len(serverInfos))
	return serverInfos
}

func (a *App) UseServer(info ServerInfo) error {
	srv := &parser.Server{
		Name:     info.Name,
		Address:  info.Address,
		Port:     info.Port,
		Protocol: parser.Protocol(info.Protocol),
		TLS:      info.TLS,
		UUID:     info.UUID,
		Network:  info.Network,
	}
	return config.Generate(srv, "config.json")
}

func (a *App) ExportSubscription(filterType string, limit int) string {
	var raws []string

	switch filterType {
	case "top":
		raws = a.checkedRaws
		if limit > 0 && len(raws) > limit {
			raws = raws[:limit]
		}
	case "safe":
		for _, info := range a.checkedInfos {
			if info.Security >= 60 {
				raws = append(raws, info.Raw)
			}
		}
	case "tls":
		for _, info := range a.checkedInfos {
			if info.TLSVerified {
				raws = append(raws, info.Raw)
			}
		}
	default:
		raws = a.checkedRaws
	}

	joined := strings.Join(raws, "\n")
	return base64.StdEncoding.EncodeToString([]byte(joined))
}

func (a *App) startAutoUpdate(hours int) {
	if a.ticker != nil {
		a.ticker.Stop()
	}
	a.ticker = time.NewTicker(time.Duration(hours) * time.Hour)
	go func() {
		for range a.ticker.C {
			servers := a.FetchAndCheck()
			runtime.EventsEmit(a.ctx, "servers-updated", servers)
		}
	}()
}

func (a *App) SetUpdateInterval(hours int) {
	a.startAutoUpdate(hours)
}

func (a *App) ShowWindow() {
	runtime.WindowShow(a.ctx)
}

func (a *App) HideWindow() {
	runtime.WindowHide(a.ctx)
}

func (a *App) SetupVPS(host string, port int, user string, password string) (string, error) {
	cfg := vps.Config{
		Host:     host,
		Port:     port,
		User:     user,
		Password: password,
	}

	client, err := vps.Connect(cfg)
	if err != nil {
		return "", fmt.Errorf("ошибка подключения: %w", err)
	}
	defer client.Close()

	// устанавливаем v2ray
	if err := vps.InstallV2Ray(client); err != nil {
		return "", fmt.Errorf("ошибка установки: %w", err)
	}

	// настраиваем и получаем ссылку
	link, err := vps.SetupV2Ray(client)
	if err != nil {
		return "", fmt.Errorf("ошибка настройки: %w", err)
	}

	return link, nil
}

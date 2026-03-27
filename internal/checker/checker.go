package checker

import (
	"crypto/tls"
	"fmt"
	"net"
	"sync"
	"time"
	"v2ray-tool/internal/parser"

	"github.com/ip2location/ip2location-go/v9"
)

var db *ip2location.DB

type Result struct {
	Server  *parser.Server
	Alive   bool
	Latency time.Duration
}

func checkOne(server *parser.Server, timeout time.Duration) Result {
	addr := fmt.Sprintf("%s:%d", server.Address, server.Port)

	start := time.Now()

	conn, err := net.DialTimeout("tcp", addr, timeout)
	latency := time.Since(start)
	if err != nil {
		return Result{Server: server, Alive: false}
	}

	conn.Close()
	return Result{Server: server, Alive: true, Latency: latency}
}

func CheckAll(servers []*parser.Server, timeout time.Duration) []Result {
	results := make([]Result, len(servers))
	var wg sync.WaitGroup

	for i, server := range servers {
		wg.Add(1)
		go func(i int, server *parser.Server) {
			defer wg.Done()
			results[i] = checkOne(server, timeout)
		}(i, server)
	}
	wg.Wait()
	return results
}

func SecurityScore(srv *parser.Server) int {
	score := 0

	switch string(srv.Protocol) {
	case "vless", "trojan":
		score += 30
	case "vmess":
		score += 0
	}

	if srv.TLS {
		score += 30
	}

	switch srv.Port {
	case 443, 80, 8443, 2053, 2083, 2087, 2096:
		score += 20
	}

	switch srv.Network {
	case "ws", "grpc":
		score += 20
	}

	return score
}

func CheckTLSCert(address string, port int) bool {
	conn, err := tls.DialWithDialer(
		&net.Dialer{Timeout: 3 * time.Second},
		"tcp",
		fmt.Sprintf("%s:%d", address, port),
		&tls.Config{InsecureSkipVerify: false},
	)
	if err != nil {
		fmt.Println("Error: ", err)
		return false
	}
	fmt.Println("Checked: ", conn.ConnectionState().PeerCertificates)
	conn.Close()
	return true
}

func InitGeoIP(dbPath string) error {
	var err error
	db, err = ip2location.OpenDB(dbPath)
	return err
}

func GetCountryCode(ip string) string {
	if db == nil {
		return ""
	}
	results, err := db.Get_country_short(ip)
	if err != nil || results.Country_short == "-" {
		return ""
	}
	return results.Country_short
}

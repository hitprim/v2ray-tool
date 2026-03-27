package vps

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

type Config struct {
	Host     string
	Port     int
	User     string
	Password string
}

func Connect(cfg Config) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User: cfg.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(cfg.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	return ssh.Dial("tcp", addr, config)
}

func RunCommand(client *ssh.Client, cmd string) (string, error) {
	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	out, err := session.CombinedOutput(cmd)
	return string(out), err
}

func InstallV2Ray(client *ssh.Client) error {
	commands := []string{
		"apt update -y",
		"bash <(curl -L https://raw.githubusercontent.com/v2fly/fhs-install-v2ray/master/install-release.sh)",
		"systemctl enable v2ray",
		"systemctl start v2ray",
	}

	for _, cmd := range commands {
		out, err := RunCommand(client, cmd)
		fmt.Println(cmd, "→", out)
		if err != nil {
			return fmt.Errorf("ошибка при '%s': %w", cmd, err)
		}
	}
	return nil
}

func SetupV2Ray(client *ssh.Client) (string, error) {
	// генерируем UUID
	uuid, err := RunCommand(client, "cat /proc/sys/kernel/random/uuid")
	if err != nil {
		return "", err
	}
	uuid = strings.TrimSpace(uuid)

	// создаём конфиг v2ray на сервере
	config := fmt.Sprintf(`{
  "inbounds": [{
    "port": 443,
    "protocol": "vless",
    "settings": {
      "clients": [{"id": "%s", "encryption": "none"}],
      "decryption": "none"
    },
    "streamSettings": {"network": "tcp", "security": "none"}
  }],
  "outbounds": [{"protocol": "freedom"}]
}`, uuid)

	// записываем конфиг
	cmd := fmt.Sprintf("echo '%s' > /usr/local/etc/v2ray/config.json", config)
	_, err = RunCommand(client, cmd)
	if err != nil {
		return "", err
	}

	// перезапускаем v2ray
	_, err = RunCommand(client, "systemctl restart v2ray")
	if err != nil {
		return "", err
	}

	// получаем IP сервера
	ip, err := RunCommand(client, "curl -s ifconfig.me")
	if err != nil {
		return "", err
	}
	ip = strings.TrimSpace(ip)

	// формируем vless ссылку
	link := fmt.Sprintf("vless://%s@%s:443?encryption=none&security=none&type=tcp#MyVPS", uuid, ip)
	return link, nil
}

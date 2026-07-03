package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func init() {
	// 锁定主协程到主系统线程，这是 Windows GUI 程序不卡死的关键
	runtime.LockOSThread()
}

const (
	appVersion        = "0.2.0"
	discoveryRequest  = "VOICEPASTE_DISCOVER_V1"
	discoveryResponse = "VOICEPASTE_RECEIVER_V1"
)

type pasteRequest struct {
	Text   string `json:"text"`
	Suffix string `json:"suffix"`
	Paste  *bool  `json:"paste"`
}

type discoveryReply struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Hostname string `json:"hostname"`
	Port     int    `json:"port"`
	Version  string `json:"version"`
}

type pasteResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

type infoResponse struct {
	OK      bool   `json:"ok"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

type appConfig struct {
	Token string `json:"token"`
}

type serverOptions struct {
	Token            string
	AutoPaste        bool
	RestoreClipboard bool
	DryRun           bool
}

type receiverRuntime struct {
	Server    *http.Server
	Host      string
	Port      int
	Token     string
	Discovery bool
}

func main() {
	host := flag.String("host", "0.0.0.0", "listen address")
	port := flag.Int("port", 8765, "listen port")
	tokenFlag := flag.String("token", "", "pairing token")
	autoPaste := flag.Bool("paste", true, "paste into current cursor position after receiving text")
	restoreClipboard := flag.Bool("restore-clipboard", false, "restore previous clipboard content after paste attempt")
	dryRun := flag.Bool("dry-run", false, "accept requests without touching clipboard or keyboard")
	discovery := flag.Bool("discovery", true, "answer UDP LAN discovery probes on the same port")
	selfTest := flag.Bool("self-test", false, "paste a local test string after a short delay, then exit")
	selfTestDelay := flag.Duration("self-test-delay", 5*time.Second, "delay before self-test paste")
	selfTestText := flag.String("self-test-text", "VoicePaste self-test OK", "text to paste in self-test mode")
	installStartup := flag.Bool("startup-install", false, "install current executable into user Startup folder")
	removeStartup := flag.Bool("startup-remove", false, "remove user Startup folder command")
	ui := flag.Bool("ui", false, "show the Windows setup window")
	flag.Parse()

	if *installStartup {
		if err := installStartupCommand(*port, false); err != nil {
			log.Fatalf("install startup failed: %v", err)
		}
		fmt.Println("Startup command installed.")
		return
	}
	if *removeStartup {
		if err := removeStartupCommand(); err != nil {
			log.Fatalf("remove startup failed: %v", err)
		}
		fmt.Println("Startup command removed.")
		return
	}
	if *selfTest {
		if err := runSelfTest(*selfTestDelay, *selfTestText); err != nil {
			log.Fatalf("self-test failed: %v", err)
		}
		return
	}
	exeName := filepath.Base(os.Args[0])
	defaultGUI := runtime.GOOS == "windows" && flag.NFlag() == 0 && (strings.EqualFold(exeName, "VoicePaste.exe") || exeName == "语贴.exe")
	if *ui || defaultGUI {
		if err := runWindowsUI(*host, *port, strings.TrimSpace(*tokenFlag), *autoPaste, *restoreClipboard, *dryRun, *discovery); err != nil {
			log.Fatalf("ui failed: %v", err)
		}
		return
	}

	runtime, err := startReceiver(*host, *port, strings.TrimSpace(*tokenFlag), *autoPaste, *restoreClipboard, *dryRun, *discovery, true)
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(runtime.Server.ListenAndServe())
}

func startReceiver(host string, port int, tokenFlag string, autoPaste, restoreClipboard, dryRun, discovery, print bool) (*receiverRuntime, error) {
	cfg, err := loadOrCreateConfig()
	if err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}
	token := strings.TrimSpace(tokenFlag)
	if token == "" {
		token = cfg.Token
	}

	mux := newHTTPHandler(serverOptions{
		Token:            token,
		AutoPaste:        autoPaste,
		RestoreClipboard: restoreClipboard,
		DryRun:           dryRun,
	})

	if discovery {
		go runDiscoveryResponder(host, port)
	}
	if print {
		printStartup(port, token, discovery)
	}
	return &receiverRuntime{
		Server: &http.Server{
			Addr:              fmt.Sprintf("%s:%d", host, port),
			Handler:           logRequests(mux),
			ReadHeaderTimeout: 5 * time.Second,
		},
		Host:      host,
		Port:      port,
		Token:     token,
		Discovery: discovery,
	}, nil
}

func (r *receiverRuntime) shutdown() {
	if r == nil || r.Server == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_ = r.Server.Shutdown(ctx)
}

func runSelfTest(delay time.Duration, text string) error {
	if runtime.GOOS != "windows" {
		return errors.New("self-test is only supported on Windows")
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("self-test text is empty")
	}
	fmt.Println("语贴 self-test")
	fmt.Println("--------------------")
	fmt.Printf("Focus any Windows text field within %s.\n", delay.Round(time.Second))
	fmt.Println("语贴 will set the clipboard and send Ctrl+V once.")
	time.Sleep(delay)

	if err := writeClipboardText(text); err != nil {
		return err
	}
	time.Sleep(80 * time.Millisecond)
	if err := sendPasteShortcut(); err != nil {
		return err
	}
	fmt.Println("Self-test paste sent.")
	return nil
}

func newHTTPHandler(options serverOptions) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = fmt.Fprintf(w, "语贴 Receiver\nPOST /paste with Authorization: Bearer <token>\n")
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, pasteResponse{OK: true, Message: "ready"})
	})
	mux.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, infoResponse{OK: true, Name: "语贴 Receiver", Version: appVersion})
	})
	mux.HandleFunc("/auth-check", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, pasteResponse{OK: false, Message: "method not allowed"})
			return
		}
		if !authorized(r, options.Token) {
			writeJSON(w, http.StatusUnauthorized, pasteResponse{OK: false, Message: "unauthorized"})
			return
		}
		writeJSON(w, http.StatusOK, pasteResponse{OK: true, Message: "authorized"})
	})
	mux.HandleFunc("/paste", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, pasteResponse{OK: false, Message: "method not allowed"})
			return
		}
		if !authorized(r, options.Token) {
			writeJSON(w, http.StatusUnauthorized, pasteResponse{OK: false, Message: "unauthorized"})
			return
		}

		var req pasteRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512*1024))
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, pasteResponse{OK: false, Message: "invalid JSON"})
			return
		}

		text := applySuffix(req.Text, req.Suffix)
		if strings.TrimSpace(text) == "" {
			writeJSON(w, http.StatusBadRequest, pasteResponse{OK: false, Message: "empty text"})
			return
		}

		shouldPaste := options.AutoPaste
		if req.Paste != nil {
			shouldPaste = *req.Paste
		}

		if !options.DryRun {
			previous, hadPrevious, _ := readClipboardText()
			if err := writeClipboardText(text); err != nil {
				writeJSON(w, http.StatusInternalServerError, pasteResponse{OK: false, Message: err.Error()})
				return
			}
			if shouldPaste {
				time.Sleep(80 * time.Millisecond)
				if err := sendPasteShortcut(); err != nil {
					writeJSON(w, http.StatusInternalServerError, pasteResponse{OK: false, Message: err.Error()})
					return
				}
			}
			if options.RestoreClipboard && hadPrevious {
				time.Sleep(250 * time.Millisecond)
				_ = writeClipboardText(previous)
			}
		}

		writeJSON(w, http.StatusOK, pasteResponse{OK: true})
	})
	return mux
}

func authorized(r *http.Request, token string) bool {
	if token == "" {
		return true
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	return auth == "Bearer "+token || strings.TrimSpace(r.URL.Query().Get("token")) == token
}

func applySuffix(text, suffix string) string {
	switch strings.ToLower(strings.TrimSpace(suffix)) {
	case "space":
		return text + " "
	case "newline", "enter":
		return text + "\r\n"
	default:
		return text
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func runDiscoveryResponder(host string, port int) {
	listenIP := net.ParseIP(host)
	if listenIP == nil || listenIP.IsUnspecified() {
		listenIP = net.IPv4zero
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: listenIP, Port: port})
	if err != nil {
		log.Printf("discovery disabled: %v", err)
		return
	}
	defer conn.Close()

	hostname, _ := os.Hostname()
	reply := discoveryReply{
		Type:     discoveryResponse,
		Name:     "语贴 Receiver",
		Hostname: hostname,
		Port:     port,
		Version:  appVersion,
	}
	payload, _ := json.Marshal(reply)
	buf := make([]byte, 512)
	for {
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			log.Printf("discovery read failed: %v", err)
			continue
		}
		if strings.TrimSpace(string(buf[:n])) != discoveryRequest {
			continue
		}
		if _, err := conn.WriteToUDP(payload, remote); err != nil {
			log.Printf("discovery reply failed: %v", err)
		}
	}
}

func printStartup(port int, token string, discovery bool) {
	fmt.Println("语贴 Receiver")
	fmt.Println("-------------------")
	fmt.Printf("Version: %s\n", appVersion)
	for _, ip := range localIPv4s() {
		fmt.Printf("Android host: %s\n", ip)
	}
	fmt.Printf("Port: %d\n", port)
	fmt.Printf("Token: %s\n", token)
	fmt.Printf("Discovery: %v\n", discovery)
	fmt.Println()
	fmt.Println("Keep this window running. Put the Windows cursor in a text field, then send from Android.")
	fmt.Println("Firewall: allow Private network access if Windows asks.")
	fmt.Println()
}

func localIPv4s() []string {
	var ips []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return ips
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ip = ip.To4()
			if ip != nil {
				ips = append(ips, ip.String())
			}
		}
	}
	return ips
}

func configPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "VoicePaste", "config.json"), nil
}

func loadOrCreateConfig() (appConfig, error) {
	path, err := configPath()
	if err != nil {
		return appConfig{}, err
	}
	data, err := os.ReadFile(path)
	if err == nil {
		var cfg appConfig
		if json.Unmarshal(data, &cfg) == nil && strings.TrimSpace(cfg.Token) != "" {
			return cfg, nil
		}
	}
	if !errors.Is(err, os.ErrNotExist) && err != nil {
		return appConfig{}, err
	}

	cfg := appConfig{Token: randomToken()}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return appConfig{}, err
	}
	out, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(path, out, 0o600); err != nil {
		return appConfig{}, err
	}
	return cfg, nil
}

func randomToken() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func startupCommandPath() (string, error) {
	if runtime.GOOS != "windows" {
		return "", errors.New("startup install is only supported on Windows")
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", errors.New("APPDATA is not set")
	}
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "VoicePaste.vbs"), nil
}

func installStartupCommand(port int, ui bool) error {
	path, err := startupCommandPath()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := fmt.Sprintf("-port %d", port)
	if ui {
		args = "-ui " + args
	}
	body := fmt.Sprintf("Set shell = CreateObject(\"WScript.Shell\")\r\nshell.Run Chr(34) & \"%s\" & Chr(34) & \" %s\", 1, False\r\n", exe, args)
	return os.WriteFile(path, []byte(body), 0o600)
}

func removeStartupCommand() error {
	path, err := startupCommandPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	oldPath := strings.TrimSuffix(path, ".vbs") + "Receiver.cmd"
	if err := os.Remove(oldPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

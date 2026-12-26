package proroots

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

type runtimeDiscoveryInfo struct {
	URL      string `json:"url"`
	Addr     string `json:"addr"`
	Port     int    `json:"port"`
	PID      int    `json:"pid"`
	Version  string `json:"version,omitempty"`
	Headless bool   `json:"headless"`
}

func resolveDefaultConfigDir(explicit string) string {
	if v := strings.TrimSpace(explicit); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("PROROOTS_CONFIG_DIR")); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "proroots")
}

// DiscoverRuntimeURL inspects <configDir>/runtime.json (defaulting to
// PROROOTS_CONFIG_DIR or ~/.config/proroots/runtime.json) and returns the
// running local Proroots server's base URL when its TCP port is actively
// accepting connections, or "" when absent or stale.
func DiscoverRuntimeURL(configDir string) string {
	dir := resolveDefaultConfigDir(configDir)
	if dir == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(dir, "runtime.json"))
	if err != nil {
		return ""
	}
	var info runtimeDiscoveryInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return ""
	}
	rawURL := strings.TrimRight(strings.TrimSpace(info.URL), "/")
	if rawURL == "" {
		return ""
	}
	probeAddr := strings.TrimSpace(info.Addr)
	if probeAddr == "" && info.Port > 0 {
		probeAddr = net.JoinHostPort("127.0.0.1", strconv.Itoa(info.Port))
	}
	if probeAddr == "" {
		if u, uerr := url.Parse(rawURL); uerr == nil && u.Host != "" {
			probeAddr = u.Host
		}
	}
	if host, port, serr := net.SplitHostPort(probeAddr); serr == nil {
		if host == "" || host == "0.0.0.0" || host == "::" {
			probeAddr = net.JoinHostPort("127.0.0.1", port)
		}
	}
	if probeAddr == "" {
		return ""
	}
	conn, err := net.DialTimeout("tcp", probeAddr, 150*time.Millisecond)
	if err != nil {
		return ""
	}
	_ = conn.Close()
	return rawURL
}

// SpawnOptions configures [ConnectOrSpawn].
type SpawnOptions struct {
	// BaseURL to probe first (defaults to PROROOTS_URL or http://127.0.0.1:8080).
	BaseURL string
	// AuthToken for connecting to an existing server (defaults to PROROOTS_AUTH_TOKEN / PROROOTS_API_KEY).
	AuthToken string
	// BinaryPath overrides the proroots executable path (defaults to PROROOTS_BIN, PATH, or standard install dir).
	BinaryPath string
	// ConfigDir overrides PROROOTS_CONFIG_DIR when spawning a local server.
	ConfigDir string
	// DBPath overrides PROROOTS_DB when spawning a local server.
	DBPath string
	// StartupTimeout bounds waiting for a newly spawned server to pass health check (default 15s).
	StartupTimeout time.Duration
	// ExtraEnv appends additional KEY=VALUE environment entries to the spawned process.
	ExtraEnv []string
}

// ManagedClient wraps a [*Client] and optionally owns a spawned local proroots
// server subprocess. Always defer mc.Close().
type ManagedClient struct {
	*Client
	cmd       *exec.Cmd
	waitCh    <-chan error
	closeOnce sync.Once
	closeErr  error
}

// Spawned reports whether this handle started a local proroots subprocess.
func (m *ManagedClient) Spawned() bool {
	return m != nil && m.cmd != nil
}

// Close stops the spawned proroots subprocess if this handle started one.
// When attached to an already-running server, Close is a no-op.
func (m *ManagedClient) Close() error {
	if m == nil || m.cmd == nil || m.cmd.Process == nil {
		return nil
	}
	m.closeOnce.Do(func() {
		m.closeErr = m.cmd.Process.Kill()
		if m.waitCh != nil {
			<-m.waitCh
		}
	})
	return m.closeErr
}

// ConnectOrSpawn connects to an already-running Proroots server if reachable
// (checking BaseURL, PROROOTS_URL, runtime.json discovery, and DefaultBaseURL);
// otherwise locates the local proroots binary, starts it in --headless mode on
// a free loopback port with a random bearer token, waits until ready, and
// returns a ManagedClient.
func ConnectOrSpawn(ctx context.Context, opts SpawnOptions) (*ManagedClient, error) {
	var candidates []string
	if explicit := strings.TrimSpace(opts.BaseURL); explicit != "" {
		candidates = append(candidates, explicit)
	} else if envURL := strings.TrimSpace(os.Getenv("PROROOTS_URL")); envURL != "" {
		candidates = append(candidates, envURL)
	} else {
		if disc := DiscoverRuntimeURL(opts.ConfigDir); disc != "" {
			candidates = append(candidates, disc)
		}
		candidates = append(candidates, DefaultBaseURL)
	}

	for _, cand := range candidates {
		probeClient := NewClient(Options{
			BaseURL:     cand,
			AuthToken:   opts.AuthToken,
			CallTimeout: 1500 * time.Millisecond,
		})
		probeCtx, cancelProbe := context.WithTimeout(ctx, 1500*time.Millisecond)
		_, err := probeClient.GetVersion(probeCtx)
		cancelProbe()
		if err == nil {
			return &ManagedClient{
				Client: NewClient(Options{BaseURL: cand, AuthToken: opts.AuthToken}),
			}, nil
		}
	}

	bin, err := findProrootsBinary(opts.BinaryPath)
	if err != nil {
		return nil, err
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("proroots: reserve loopback port: %w", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	token := strings.TrimSpace(opts.AuthToken)
	if token == "" {
		raw := make([]byte, 24)
		if _, err := rand.Read(raw); err != nil {
			return nil, fmt.Errorf("proroots: generate auth token: %w", err)
		}
		token = hex.EncodeToString(raw)
	}

	cmd := exec.Command(bin, "--headless")
	hideSubprocessWindow(cmd)
	env := append([]string(nil), os.Environ()...)
	env = append(env,
		"PROROOTS_HEADLESS=1",
		"PROROOTS_NO_BROWSER=1",
		"PROROOTS_ADDR="+addr,
		"PROROOTS_AUTH_TOKEN="+token,
	)
	if opts.ConfigDir != "" {
		env = append(env, "PROROOTS_CONFIG_DIR="+opts.ConfigDir)
	}
	if opts.DBPath != "" {
		env = append(env, "PROROOTS_DB="+opts.DBPath)
	}
	env = append(env, opts.ExtraEnv...)
	cmd.Env = env

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("proroots: spawn %s: %w", bin, err)
	}
	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
	}()

	baseURL := "http://" + addr
	client := NewClient(Options{BaseURL: baseURL, AuthToken: token})
	mc := &ManagedClient{Client: client, cmd: cmd, waitCh: waitCh}

	timeout := opts.StartupTimeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	deadline := time.Now().Add(timeout)
	hc := &http.Client{Timeout: time.Second}
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			_ = mc.Close()
			return nil, ctx.Err()
		case werr := <-waitCh:
			mc.closeOnce.Do(func() {})
			if werr != nil {
				return nil, fmt.Errorf("proroots: spawned server exited prematurely: %w", werr)
			}
			return nil, fmt.Errorf("proroots: spawned server exited prematurely (code 0)")
		default:
		}
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/public/version", nil)
		resp, rerr := hc.Do(req)
		if rerr == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return mc, nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = mc.Close()
	return nil, fmt.Errorf("proroots: spawned server at %s did not become ready within %s", baseURL, timeout)
}

func findProrootsBinary(explicit string) (string, error) {
	if explicit != "" {
		if _, err := os.Stat(explicit); err == nil {
			return explicit, nil
		}
		return "", fmt.Errorf("proroots: binary not found at %s", explicit)
	}
	if envBin := strings.TrimSpace(os.Getenv("PROROOTS_BIN")); envBin != "" {
		if _, err := os.Stat(envBin); err == nil {
			return envBin, nil
		}
	}
	if pathBin, err := exec.LookPath("proroots"); err == nil {
		return pathBin, nil
	}
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			cand := filepath.Join(local, "Programs", "Proroots", "proroots.exe")
			if _, err := os.Stat(cand); err == nil {
				return cand, nil
			}
		}
	} else if home, err := os.UserHomeDir(); err == nil {
		cand := filepath.Join(home, ".local", "bin", "proroots")
		if _, err := os.Stat(cand); err == nil {
			return cand, nil
		}
	}
	return "", fmt.Errorf("proroots: could not find proroots binary (set PROROOTS_BIN or SpawnOptions.BinaryPath)")
}

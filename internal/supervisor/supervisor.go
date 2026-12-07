package supervisor

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"wadbd/internal/config"
	"wadbd/internal/firewall"
	"wadbd/internal/props"
	"wadbd/internal/tcp"
)

var (
	supMu sync.Mutex
)

const (
	listenTimeout = 2 * time.Second
	minBackoff    = 15 * time.Second
	maxBackoff    = 5 * time.Minute
)

type Status struct {
	AdbdStatus          string        `json:"adbd_status"`
	AdbdPid             int           `json:"adbd_pid"`
	Port                int           `json:"port"`
	Listening           bool          `json:"listening"`
	Enabled             bool          `json:"enabled"`
	BootEnabled         bool          `json:"boot_enabled"`
	BootPort            int           `json:"boot_port"`
	AuthMode            string        `json:"auth_mode"`
	AuthSupported       bool          `json:"auth_supported"`
	Notify              bool          `json:"notify"`
	Sessions            []tcp.Session `json:"sessions"`
	Bindings            []string      `json:"bindings"`
	ActiveRules         []string      `json:"active_rules"`
	UsbFunctionFSPaused bool          `json:"usb_functionfs_paused"`
}

// StartAdbd applies port and properties, restarts adbd, and waits for it to listen on port.
func StartAdbd(port int, authMode string) error {
	supMu.Lock()
	defer supMu.Unlock()

	if port <= 0 || port > 65535 {
		port = config.DefaultPort
	}
	portStr := strconv.Itoa(port)

	// Set runtime TCP port (boot persistence is managed by wadbd daemon via config.json)
	_ = props.Set("service.adb.tcp.port", portStr)

	// Xiaomi HyperOS fix: prevent adbd kill on USB unplug
	_ = props.SetPersistent("persist.adb.tls_server.enable", "1")

	// FunctionFS spin loop suppression: if USB is not in ADB mode, pause USB FunctionFS
	usbConfig := props.Get("sys.usb.config")
	if !strings.Contains(usbConfig, "adb") {
		_ = props.Set("sys.usb.adb.disabled", "1")
	}

	// Prepare authentication mode, restart adbd once, then restore temporary properties
	restoreAuth := prepareAuthMode(authMode)
	restartAdbd()
	err := waitListening(port)
	if restoreAuth != nil {
		restoreAuth()
	}

	return err
}

func waitListening(port int) error {
	deadline := time.Now().Add(listenTimeout)
	for {
		listening, err := tcp.IsListening(port)
		if err != nil || listening {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("adbd is not listening on port %d (init.svc.adbd=%q)", port, props.Get("init.svc.adbd"))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Problem describes why adbd cannot accept TCP connections on port, or returns "".
func Problem(port int) string {
	// Wait out any restart in progress so it is not mistaken for a failure.
	supMu.Lock()
	defer supMu.Unlock()
	return problemLocked(port)
}

func problemLocked(port int) string {
	listening, err := tcp.IsListening(port)
	state := props.Get("init.svc.adbd")
	if healthy(listening, err, state) {
		return ""
	}
	return fmt.Sprintf("adbd is not listening on port %d (init.svc.adbd=%q, service.adb.tcp.port=%q)", port, state, props.Get("service.adb.tcp.port"))
}

// healthy judges adbd by its listening socket. The service state is only a
// fallback for when the socket tables cannot be read: some ROMs cannot update
// init.svc.adbd and leave a stale value behind.
func healthy(listening bool, listenErr error, serviceState string) bool {
	if listenErr != nil {
		return serviceState == "running"
	}
	return listening
}

// check reads the config and adbd state together under the restart lock, so that
// a concurrent enable or disable is never judged against stale settings.
func check(cfgGetter func() config.Config) (config.Config, string) {
	supMu.Lock()
	defer supMu.Unlock()

	cfg := cfgGetter()
	if !cfg.Enabled {
		return cfg, ""
	}
	problem := problemLocked(cfg.Port)
	// Keep the port across adbd restarts that wadbd did not initiate.
	if portStr := strconv.Itoa(cfg.Port); problem == "" && props.Get("service.adb.tcp.port") != portStr {
		log.Printf("[watchdog] service.adb.tcp.port was changed, restoring %s", portStr)
		_ = props.Set("service.adb.tcp.port", portStr)
	}
	return cfg, problem
}

// healer decides when to restart an unhealthy adbd. A single bad check is
// ignored, and repeated restarts back off so that a port which cannot be opened
// does not turn into a restart loop.
type healer struct {
	failures  int
	backoff   time.Duration
	notBefore time.Time
}

func (h *healer) shouldRestart(healthy bool, now time.Time) bool {
	if healthy {
		*h = healer{}
		return false
	}
	h.failures++
	if h.failures < 2 || now.Before(h.notBefore) {
		return false
	}
	h.backoff = min(max(2*h.backoff, minBackoff), maxBackoff)
	h.notBefore = now.Add(h.backoff)
	return true
}

// StopAdbd disables wireless ADB and flushes firewall rules.
func StopAdbd() error {
	supMu.Lock()
	defer supMu.Unlock()

	_ = props.Set("service.adb.tcp.port", "-1")
	if p := props.Get("persist.adb.tcp.port"); p != "" && p != "-1" {
		_ = props.SetPersistent("persist.adb.tcp.port", "-1")
	}
	_ = props.Set("sys.usb.adb.disabled", "0")

	restartAdbd()
	return nil
}

func restartAdbd() {
	_ = exec.Command("/system/bin/stop", "adbd").Run()
	for i := 0; i < 10; i++ {
		if props.Get("init.svc.adbd") == "stopped" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = exec.Command("/system/bin/start", "adbd").Run()
	for i := 0; i < 20; i++ {
		if props.Get("init.svc.adbd") == "running" {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
}

func prepareAuthMode(mode string) func() {
	rp := props.FindResetprop()
	if rp == "" {
		return nil
	}

	desiredSecure := "1"
	if mode == "open" {
		desiredSecure = "0"
	}

	currentSecure := props.Get("ro.adb.secure")
	currentDebug := props.Get("ro.debuggable")
	if currentDebug == "" {
		currentDebug = "0"
	}
	verified := props.Get("ro.boot.verifiedbootstate")

	if currentSecure != desiredSecure {
		_ = exec.Command(rp, "-n", "ro.adb.secure", desiredSecure).Run()
	}

	// If open mode requested on locked user build, temporarily expose ro.debuggable while adbd starts.
	if mode == "open" && currentDebug != "1" && verified != "orange" {
		if exec.Command(rp, "-n", "ro.debuggable", "1").Run() == nil {
			return func() {
				_ = exec.Command(rp, "-n", "ro.debuggable", currentDebug).Run()
			}
		}
	}
	return nil
}

// Watchdog continuously checks adbd health, Xiaomi properties, and FunctionFS state.
func Watchdog(ctx context.Context, cfgGetter func() config.Config) {
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()
	var heal healer

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// 1. Verify adbd is running and actually accepting TCP connections
			cfg, problem := check(cfgGetter)
			if !cfg.Enabled {
				heal = healer{}
				continue
			}
			if problem == "" && heal.backoff > 0 {
				log.Printf("[watchdog] adbd is listening on port %d again", cfg.Port)
			}
			if heal.shouldRestart(problem == "", time.Now()) && cfgGetter().Enabled {
				log.Printf("[watchdog] %s, restarting adbd", problem)
				if err := StartAdbd(cfg.Port, cfg.AuthMode); err != nil {
					log.Printf("[watchdog] restart failed: %v; retrying in %s or later", err, heal.backoff)
				}
				if err := firewall.ApplyConfig(cfg.Port, cfg.Bindings); err != nil {
					log.Printf("[watchdog] firewall: %v", err)
				}
			}

			// 2. Enforce Xiaomi HyperOS keepalive property
			if props.Get("persist.adb.tls_server.enable") != "1" {
				_ = props.SetPersistent("persist.adb.tls_server.enable", "1")
			}

			// 3. Keep FunctionFS paused when USB ADB is unused
			usbConfig := props.Get("sys.usb.config")
			if !strings.Contains(usbConfig, "adb") {
				if props.Get("sys.usb.adb.disabled") != "1" {
					_ = props.Set("sys.usb.adb.disabled", "1")
				}
			} else {
				if props.Get("sys.usb.adb.disabled") == "1" {
					_ = props.Set("sys.usb.adb.disabled", "0")
				}
			}

			// 4. Update TCP sessions and notifications
			sessions, err := tcp.GetActiveSessions(cfg.Port)
			if err == nil {
				tcp.UpdateNotifications(sessions, cfg.Notify)
			}
		}
	}
}

// QueryStatus returns the comprehensive runtime diagnostic status.
func QueryStatus(cfg config.Config) Status {
	svcState := props.Get("init.svc.adbd")
	pidStr := props.Get("init.svc_debug_pid.adbd")
	pid, _ := strconv.Atoi(pidStr)

	sessions, _ := tcp.GetActiveSessions(cfg.Port)
	listening, _ := tcp.IsListening(cfg.Port)
	rules := firewall.GetActiveRules()

	authSupported := props.FindResetprop() != ""

	return Status{
		AdbdStatus:          svcState,
		AdbdPid:             pid,
		Port:                cfg.Port,
		Listening:           listening,
		Enabled:             cfg.Enabled,
		BootEnabled:         cfg.EnableOnBoot,
		BootPort:            cfg.Port,
		AuthMode:            cfg.AuthMode,
		AuthSupported:       authSupported,
		Notify:              cfg.Notify,
		Sessions:            sessions,
		Bindings:            cfg.Bindings,
		ActiveRules:         rules,
		UsbFunctionFSPaused: props.Get("sys.usb.adb.disabled") == "1",
	}
}

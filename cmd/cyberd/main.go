// cyberd - All-in-one toolkit for Quectel RGMII modems
// Integrates: wantasticd (AT queue), OpenSSH, CFUN fix, Entware, CyberAntennas web panel
package main

import (
	"bufio"
	"cyberd/internal/atqueue"
	"cyberd/internal/web"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
)

const (
	Version    = "cyberd-1.0.0"
	InstallDir = "/usrdata/cyberd"
	TmpDir     = "/tmp/cyberd"
)

var verbose = flag.Bool("v", false, "Verbose output")

type CommandFunc func([]string)

var commands = map[string]CommandFunc{
	"install":     cmdInstall,
	"uninstall":   cmdUninstall,
	"daemon":      cmdDaemon,
	"run-daemon":  cmdRunDaemon,
	"at":          cmdAT,
	"status":      cmdStatus,
	"web":         cmdWeb,
	"ssh":         cmdSSH,
	"wantastic":   cmdWantastic,
	"tailscale":   cmdTailscale,
	"entware":     cmdEntware,
	"cfun-fix":    cmdCFUNFix,
	"interactive": cmdInteractive,
	"ui":          cmdInteractive,
	"help":        cmdHelp,
	"version":     cmdVersion,
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `
CyberD %s - All-in-one toolkit for Quectel RM5xxx modems

USAGE:
  %s <command> [options]
  %s interactive                # Launch interactive UI

COMMANDS:
  install          Full installation (wantasticd + web + ssh + cfun-fix)
  uninstall        Remove cyberd and all components
  daemon           Manage AT queue daemon service
  at <cmd>         Send AT command via queue
  at -i            Interactive AT mode
  web start        Start web panel server
  web stop         Stop web panel
  ssh install      Install OpenSSH server
  wantastic setup  Install wantastic SMS/AT tool
  tailscale setup  Install Tailscale VPN
  entware setup    Setup Entware opkg repositories
  cfun-fix         Apply CFUN=0 fix and create service
  interactive      Launch interactive TUI menu
  status           Show modem status
  help             Show this help
  version          Show version

DAEMON COMMANDS:
  cyberd daemon install         # Install daemon service
  cyberd daemon start           # Start daemon
  cyberd daemon stop            # Stop daemon
  cyberd daemon restart         # Restart daemon
  cyberd daemon enable          # Enable auto-start on boot
  cyberd daemon disable         # Disable auto-start on boot
  cyberd daemon status          # Check daemon status
  cyberd daemon logs            # View daemon logs

EXAMPLES:
  %s install                    # Full install
  %s daemon install             # Install daemon service
  %s daemon enable              # Enable auto-start
  %s daemon start               # Start daemon
  %s at "AT+CSQ"                # Send AT command
  %s at -i                      # Interactive AT terminal
  %s web start                  # Start web panel on :8080
  %s ssh install                # Install OpenSSH only

`, Version, os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0])
	}

	if len(os.Args) < 2 {
		// No command given - launch interactive mode if terminal
		if isTerminal() {
			cmdInteractive(nil)
		} else {
			flag.Usage()
			os.Exit(1)
		}
		return
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	// Parse global flags
	for i := 0; i < len(args); i++ {
		if args[i] == "-v" {
			*verbose = true
			args = append(args[:i], args[i+1:]...)
			break
		}
	}

	if fn, ok := commands[cmd]; ok {
		fn(args)
	} else {
		Error("Unknown command: %s", cmd)
		fmt.Fprintf(os.Stderr, "Run '%s help' for usage\n", os.Args[0])
		os.Exit(1)
	}
}

// cmdInstall - Full installation
func cmdInstall(args []string) {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	withSSH := fs.Bool("ssh", true, "Install OpenSSH")
	withWeb := fs.Bool("web", true, "Install web panel")
	withEntware := fs.Bool("entware", false, "Setup Entware")
	withCFUN := fs.Bool("cfun-fix", true, "Apply CFUN fix")
	withWantastic := fs.Bool("wantastic", false, "Install wantastic SMS tool")
	withTailscale := fs.Bool("tailscale", false, "Install Tailscale VPN")
	fs.Parse(args)

	Info("CyberD Installer v%s", Version)
	Info("Target: /usrdata/cyberd")

	// Remount filesystem rw
	run("mount", "-o", "remount,rw", "/")
	defer run("mount", "-o", "remount,ro", "/")

	// Create directories
	Info("Creating directories...")
	os.MkdirAll(InstallDir, 0755)
	os.MkdirAll(TmpDir, 0755)
	os.MkdirAll(InstallDir+"/web", 0755)

	// Install binary
	Info("Installing cyberd binary...")
	ex, _ := os.Executable()
	cp(ex, InstallDir+"/cyberd")
	os.Chmod(InstallDir+"/cyberd", 0755)

	// Create symlinks
	os.Symlink(InstallDir+"/cyberd", "/usr/bin/cyberd")

	// Install systemd services
	Info("Installing systemd services...")
	installService()
	installWebService()

	// Setup serial bridges (socat)
	setupSerialBridges()

	// Optional components
	if *withCFUN {
		Info("Setting up CFUN fix...")
		setupCFUNFix()
	}

	if *withSSH {
		Info("Installing OpenSSH...")
		installOpenSSH()
	}

	if *withEntware {
		Info("Setting up Entware...")
		setupEntware()
	}

	if *withWeb {
		Info("Installing web panel...")
		installWebPanel()
	}

	if *withWantastic {
		Info("Installing wantastic...")
		installWantastic()
	}

	if *withTailscale {
		Info("Installing Tailscale...")
		installTailscale()
	}

	// Enable and start services
	Info("Enabling services...")
	run("systemctl", "daemon-reload")
	run("systemctl", "enable", "cyberd")
	run("systemctl", "enable", "cyberd-web")

	Info("Installation complete!")
	Info("Start daemon: cyberd daemon start")
	Info("Enable boot:  cyberd daemon enable")
	Info("Start web:    cyberd web start")
	Info("Send AT:      cyberd at \"AT+CSQ\"")
}

// cmdUninstall - Remove everything
func cmdUninstall(args []string) {
	Warn("Uninstalling CyberD...")

	// Stop services
	run("systemctl", "stop", "cyberd", "cyberd-web", "cyberd-cfun-fix")
	run("systemctl", "disable", "cyberd", "cyberd-web", "cyberd-cfun-fix")

	// Remove files
	run("mount", "-o", "remount,rw", "/")
	os.RemoveAll(InstallDir)
	os.Remove("/usr/bin/cyberd")
	os.Remove("/lib/systemd/system/cyberd.service")
	os.Remove("/lib/systemd/system/cyberd-web.service")
	os.Remove("/lib/systemd/system/cyberd-cfun-fix.service")
	os.RemoveAll("/usrdata/simplefirewall")

	Info("Uninstalled. Reboot recommended.")
}

// cmdDaemon - Manage AT queue daemon service (install/start/stop/enable/disable/status)
func cmdDaemon(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: cyberd daemon <install|start|stop|restart|enable|disable|status|logs>")
		fmt.Println()
		fmt.Println("Commands:")
		fmt.Println("  install    Install daemon as systemd service")
		fmt.Println("  start      Start the daemon service")
		fmt.Println("  stop       Stop the daemon service")
		fmt.Println("  restart    Restart the daemon service")
		fmt.Println("  enable     Enable auto-start on boot")
		fmt.Println("  disable    Disable auto-start on boot")
		fmt.Println("  status     Check daemon status")
		fmt.Println("  logs       View daemon logs")
		return
	}

	switch args[0] {
	case "install":
		installDaemonService()
	case "start":
		Info("Starting CyberD daemon...")
		run("systemctl", "start", "cyberd")
		Info("Daemon started")
	case "stop":
		Info("Stopping CyberD daemon...")
		run("systemctl", "stop", "cyberd")
		Info("Daemon stopped")
	case "restart":
		Info("Restarting CyberD daemon...")
		run("systemctl", "restart", "cyberd")
		Info("Daemon restarted")
	case "enable":
		Info("Enabling CyberD daemon...")
		run("systemctl", "enable", "cyberd")
		Info("Daemon enabled (will start on boot)")
	case "disable":
		Info("Disabling CyberD daemon...")
		run("systemctl", "disable", "cyberd")
		Info("Daemon disabled")
	case "status":
		out, _ := exec.Command("systemctl", "status", "cyberd").Output()
		fmt.Print(string(out))
	case "logs":
		Info("Showing daemon logs (Ctrl+C to exit)...")
		run("journalctl", "-u", "cyberd", "-f")
	default:
		Error("Unknown daemon command: %s", args[0])
	}
}

// cmdRunDaemon - Actually run the daemon (called by systemd service, not for direct use)
func cmdRunDaemon(args []string) {
	runDaemon()
}

// runDaemon - Actually run the daemon (called by systemd service)
func runDaemon() {
	primary := "/dev/ttyOUT2"
	secondary := "/dev/ttyOUT"
	baud := 115200

	Info("Starting CyberD AT Queue Daemon (wantasticd)")
	Info("Primary:   %s", primary)
	Info("Secondary: %s", secondary)
	Info("Baud:      %d", baud)

	// Ensure tmp directory exists
	os.MkdirAll(TmpDir, 0755)

	// Create and start server
	server, err := atqueue.NewServer(primary, secondary, baud)
	if err != nil {
		Error("Failed to start daemon: %v", err)
		os.Exit(1)
	}

	Info("Daemon running. Socket: %s", atqueue.SocketPath)

	server.Start()
}

// cmdAT - Send AT command via queue
func cmdAT(args []string) {
	fs := flag.NewFlagSet("at", flag.ExitOnError)
	interactive := fs.Bool("i", false, "Interactive mode")
	urgent := fs.Bool("u", false, "Urgent priority")
	high := fs.Bool("H", false, "High priority")
	bg := fs.Bool("b", false, "Background priority")
	timeout := fs.Int("t", 5000, "Timeout in ms")
	fs.Parse(args)

	// Interactive mode
	if *interactive || (len(fs.Args()) == 0 && !isPipe()) {
		cmdATInteractive()
		return
	}

	// Get command
	cmd := strings.Join(fs.Args(), " ")
	if cmd == "" {
		// Read from stdin
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			cmd = scanner.Text()
		}
	}

	if cmd == "" {
		Error("No AT command provided")
		os.Exit(1)
	}

	// Add priority prefix
	if *urgent {
		cmd = "URGENT:" + cmd
	} else if *high {
		cmd = "HIGH:" + cmd
	} else if *bg {
		cmd = "BG:" + cmd
	}

	// Add timeout
	cmd = fmt.Sprintf("%s:%d", cmd, *timeout)

	// Check daemon
	if !isDaemonRunning() {
		Error("Daemon not running. Start with: cyberd daemon")
		os.Exit(1)
	}

	// Send command
	resp, err := atqueue.SendCommand(cmd)
	if err != nil {
		Error("Failed: %v", err)
		os.Exit(1)
	}

	fmt.Println(resp)
}

// cmdATInteractive - Interactive AT mode
func cmdATInteractive() {
	Info("Interactive AT mode. Type 'quit' or 'exit' to quit.")
	Info("Connected to: %s", atqueue.SocketPath)
	fmt.Println()

	if !isDaemonRunning() {
		Error("Daemon not running. Start with: cyberd daemon")
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("AT> ")
		if !scanner.Scan() {
			break
		}

		cmd := scanner.Text()
		if cmd == "" {
			continue
		}
		if cmd == "quit" || cmd == "exit" {
			break
		}

		resp, err := atqueue.SendCommand(cmd + ":5000")
		if err != nil {
			Error("Error: %v", err)
			continue
		}

		fmt.Println(resp)
		fmt.Println()
	}
}

// cmdStatus - Show modem status
func cmdStatus(args []string) {
	if !isDaemonRunning() {
		Error("Daemon not running")
		os.Exit(1)
	}

	Info("Getting modem status...")

	commands := []string{
		"AT+CGMI",
		"AT+CGMM",
		"AT+CGMR",
		"AT+CSQ",
		"AT+QTEMP",
		`AT+QENG="servingcell"`,
	}

	for _, cmd := range commands {
		resp, err := atqueue.SendCommand(cmd + ":3000")
		if err != nil {
			fmt.Printf("%s: ERROR - %v\n", cmd, err)
		} else {
			fmt.Printf("%s:\n%s\n\n", cmd, resp)
		}
	}
}

// cmdWeb - Manage web panel
func cmdWeb(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: cyberd web <start|stop|status>")
		return
	}

	switch args[0] {
	case "start":
		Info("Starting web panel on :8080...")
		server := web.NewServer(":8080")
		if err := server.Start(); err != nil {
			Error("Failed to start web server: %v", err)
			os.Exit(1)
		}
	case "stop":
		run("systemctl", "stop", "cyberd-web")
		Info("Web panel stopped")
	case "status":
		out, _ := exec.Command("systemctl", "is-active", "cyberd-web").Output()
		fmt.Printf("Web panel: %s", out)
	default:
		Error("Unknown web command: %s", args[0])
	}
}

// cmdSSH - Manage OpenSSH
func cmdSSH(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: cyberd ssh <install|start|stop|status>")
		return
	}

	switch args[0] {
	case "install":
		installOpenSSH()
	case "start":
		run("systemctl", "start", "sshd")
	case "stop":
		run("systemctl", "stop", "sshd")
	case "status":
		out, _ := exec.Command("systemctl", "is-active", "sshd").Output()
		fmt.Printf("SSH: %s", out)
	default:
		Error("Unknown ssh command: %s", args[0])
	}
}

// cmdWantastic - Install/manage wantastic
func cmdWantastic(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: cyberd wantastic <setup|remove|enable|disable>")
		return
	}

	switch args[0] {
	case "setup", "install":
		installWantastic()
	case "remove", "uninstall":
		removeWantastic()
	case "enable":
		run("systemctl", "enable", "wantastic")
		run("systemctl", "start", "wantastic")
		Info("Wantastic enabled and started")
	case "disable":
		run("systemctl", "stop", "wantastic")
		run("systemctl", "disable", "wantastic")
		Info("Wantastic disabled")
	case "status":
		out, _ := exec.Command("systemctl", "is-active", "wantastic").Output()
		fmt.Printf("Wantastic: %s", out)
	default:
		Error("Unknown wantastic command: %s", args[0])
	}
}

// cmdTailscale - Install/manage Tailscale
func cmdTailscale(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: cyberd tailscale <setup|up|down|status>")
		return
	}

	switch args[0] {
	case "setup", "install":
		installTailscale()
	case "remove", "uninstall":
		removeTailscale()
	case "up":
		Info("Starting Tailscale...")
		Info("Run 'tailscale up' manually to authenticate")
		run("/usrdata/tailscale/tailscaled", "-socket", "/var/run/tailscale/tailscaled.sock")
	case "down":
		run("/usrdata/tailscale/tailscale", "down")
	case "status":
		out, _ := exec.Command("/usrdata/tailscale/tailscale", "status").Output()
		fmt.Printf("%s", out)
	default:
		Error("Unknown tailscale command: %s", args[0])
	}
}

// cmdEntware - Setup Entware
func cmdEntware(args []string) {
	if len(args) < 1 {
		setupEntware()
		return
	}

	switch args[0] {
	case "setup":
		setupEntware()
	case "update":
		if !fileExists("/opt/bin/opkg") {
			Error("Entware not installed. Run: cyberd entware setup")
			os.Exit(1)
		}
		run("/opt/bin/opkg", "update")
	case "install":
		if len(args) < 2 {
			Error("Usage: cyberd entware install <package>")
			os.Exit(1)
		}
		run("/opt/bin/opkg", "install", args[1])
	default:
		Error("Unknown entware command: %s", args[0])
	}
}

// cmdCFUNFix - Apply CFUN fix
func cmdCFUNFix(args []string) {
	setupCFUNFix()
}

// cmdVersion - Show version
func cmdVersion(args []string) {
	fmt.Println(Version)
}

// cmdHelp - Show help
func cmdHelp(args []string) {
	flag.Usage()
}

// cmdInteractive - Launch interactive TUI menu
func cmdInteractive(args []string) {
	clearScreen()
	printBanner()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		printMainMenu()
		fmt.Print("\n╰─► Select option: ")

		if !scanner.Scan() {
			break
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			interactiveInstall(scanner)
		case "2":
			interactiveServices(scanner)
		case "3":
			interactiveAT(scanner)
		case "4":
			interactiveNetwork(scanner)
		case "5":
			interactiveTools(scanner)
		case "6":
			interactiveSystem()
		case "0", "q", "quit", "exit":
			fmt.Println("\n👋 Goodbye!")
			return
		case "clear":
			clearScreen()
			printBanner()
		default:
			fmt.Println("\n❌ Invalid option. Press Enter to continue...")
			scanner.Scan()
			clearScreen()
			printBanner()
		}
	}
}

// Interactive submenus

func interactiveInstall(scanner *bufio.Scanner) {
	for {
		clearScreen()
		printBanner()
		fmt.Println("┌─ INSTALLATION MENU ─────────────────────────┐")
		fmt.Println("│                                             │")
		fmt.Println("│  [1] Full Install (recommended)             │")
		fmt.Println("│  [2] Quick Install (core only)              │")
		fmt.Println("│  [3] Custom Install (pick components)       │")
		fmt.Println("│  [4] Uninstall Everything                   │")
		fmt.Println("│                                             │")
		fmt.Println("│  [0] Back to Main Menu                      │")
		fmt.Println("│                                             │")
		fmt.Println("└─────────────────────────────────────────────┘")
		fmt.Print("\n╰─► Select: ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Println("\n🚀 Starting full installation...")
			cmdInstall([]string{})
			fmt.Println("\n✅ Installation complete! Press Enter...")
			scanner.Scan()
		case "2":
			fmt.Println("\n⚡ Quick install (core components only)...")
			cmdInstall([]string{"-entware=false", "-wantastic=false", "-tailscale=false"})
			fmt.Println("\n✅ Quick install complete! Press Enter...")
			scanner.Scan()
		case "3":
			interactiveCustomInstall(scanner)
		case "4":
			fmt.Print("\n⚠️  Are you sure? This removes everything! (yes/no): ")
			scanner.Scan()
			if strings.ToLower(strings.TrimSpace(scanner.Text())) == "yes" {
				cmdUninstall(nil)
				fmt.Println("\n✅ Uninstalled. Press Enter...")
			} else {
				fmt.Println("\n❌ Cancelled.")
			}
			scanner.Scan()
		case "0", "back":
			return
		}
	}
}

func interactiveCustomInstall(scanner *bufio.Scanner) {
	clearScreen()
	printBanner()
	fmt.Println("┌─ CUSTOM INSTALL ────────────────────────────┐")
	fmt.Println("│                                             │")
	fmt.Println("│  Toggle components (y/n):                   │")
	fmt.Println("│                                             │")

	components := []struct {
		name string
		desc string
		enabled *bool
	}{
		{"OpenSSH", "SSH server for remote access", new(bool)},
		{"Web Panel", "CyberAntennas web UI on :8080", new(bool)},
		{"CFUN Fix", "Auto CFUN=1 at boot", new(bool)},
		{"Entware", "Package manager (opkg)", new(bool)},
		{"Wantastic", "SMS/AT helper tool", new(bool)},
		{"Tailscale", "Zero-config VPN", new(bool)},
	}

	// Set defaults
	*components[0].enabled = true
	*components[1].enabled = true
	*components[2].enabled = true

	for i, c := range components {
		defaultVal := "y"
		if !*c.enabled {
			defaultVal = "n"
		}
		fmt.Printf("│  %s (%s) [%s]: ", c.name, c.desc, defaultVal)
		scanner.Scan()
		input := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if input == "y" || input == "yes" {
			*components[i].enabled = true
		} else if input == "n" || input == "no" {
			*components[i].enabled = false
		}
	}

	fmt.Println("│                                             │")
	fmt.Println("│  [i] Install with these settings            │")
	fmt.Println("│  [0] Cancel                                 │")
	fmt.Println("│                                             │")
	fmt.Println("└─────────────────────────────────────────────┘")
	fmt.Print("\n╰─► Select: ")

	scanner.Scan()
	if strings.TrimSpace(scanner.Text()) == "i" {
		args := []string{
			fmt.Sprintf("-ssh=%t", *components[0].enabled),
			fmt.Sprintf("-web=%t", *components[1].enabled),
			fmt.Sprintf("-cfun-fix=%t", *components[2].enabled),
			fmt.Sprintf("-entware=%t", *components[3].enabled),
			fmt.Sprintf("-wantastic=%t", *components[4].enabled),
			fmt.Sprintf("-tailscale=%t", *components[5].enabled),
		}
		fmt.Println("\n🔧 Installing selected components...")
		cmdInstall(args)
		fmt.Println("\n✅ Done! Press Enter...")
		scanner.Scan()
	}
}

func interactiveServices(scanner *bufio.Scanner) {
	for {
		clearScreen()
		printBanner()
		fmt.Println("┌─ SERVICE MANAGEMENT ────────────────────────┐")
		fmt.Println("│                                             │")
		fmt.Println("│  [1] Install Daemon Service                 │")
		fmt.Println("│  [2] Start CyberD Daemon (AT Queue)         │")
		fmt.Println("│  [3] Stop CyberD Daemon                     │")
		fmt.Println("│  [4] Enable Daemon (auto-start on boot)     │")
		fmt.Println("│  [5] Disable Daemon                         │")
		fmt.Println("│  [6] Start Web Panel                        │")
		fmt.Println("│  [7] Stop Web Panel                         │")
		fmt.Println("│  [8] Service Status                         │")
		fmt.Println("│  [9] Restart All Services                   │")
		fmt.Println("│                                             │")
		fmt.Println("│  [0] Back to Main Menu                      │")
		fmt.Println("│                                             │")
		fmt.Println("└─────────────────────────────────────────────┘")
		fmt.Print("\n╰─► Select: ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Println("\n📦 Installing daemon service...")
			installDaemonService()
			fmt.Println("✅ Service installed! Press Enter...")
			scanner.Scan()
		case "2":
			fmt.Println("\n🚀 Starting daemon...")
			run("systemctl", "start", "cyberd")
			fmt.Println("✅ Daemon started! Press Enter...")
			scanner.Scan()
		case "3":
			fmt.Println("\n🛑 Stopping daemon...")
			run("systemctl", "stop", "cyberd")
			fmt.Println("✅ Daemon stopped! Press Enter...")
			scanner.Scan()
		case "4":
			fmt.Println("\n🔌 Enabling daemon auto-start...")
			run("systemctl", "enable", "cyberd")
			fmt.Println("✅ Daemon enabled! Press Enter...")
			scanner.Scan()
		case "5":
			fmt.Println("\n🔌 Disabling daemon auto-start...")
			run("systemctl", "disable", "cyberd")
			fmt.Println("✅ Daemon disabled! Press Enter...")
			scanner.Scan()
		case "6":
			fmt.Println("\n🌐 Starting web panel...")
			run("systemctl", "start", "cyberd-web")
			fmt.Println("✅ Web panel started! http://192.168.225.1:8080")
			fmt.Println("Press Enter...")
			scanner.Scan()
		case "7":
			fmt.Println("\n🛑 Stopping web panel...")
			run("systemctl", "stop", "cyberd-web")
			fmt.Println("✅ Web panel stopped! Press Enter...")
			scanner.Scan()
		case "8":
			clearScreen()
			printBanner()
			fmt.Println("┌─ SERVICE STATUS ────────────────────────────┐")
			fmt.Println()
			services := []string{"cyberd", "cyberd-web", "sshd", "wantastic", "tailscaled", "entware"}
			for _, svc := range services {
				out, _ := exec.Command("systemctl", "is-active", svc).Output()
				status := strings.TrimSpace(string(out))
				icon := "🔴"
				if status == "active" {
					icon = "🟢"
				}
				fmt.Printf("  %s %-15s: %s\n", icon, svc, status)
			}
			fmt.Println()
			fmt.Println("└─────────────────────────────────────────────┘")
			fmt.Println("\nPress Enter...")
			scanner.Scan()
		case "9":
			fmt.Println("\n🔄 Restarting all services...")
			run("systemctl", "restart", "cyberd", "cyberd-web")
			fmt.Println("✅ Services restarted! Press Enter...")
			scanner.Scan()
		case "0", "back":
			return
		}
	}
}

func interactiveAT(scanner *bufio.Scanner) {
	for {
		clearScreen()
		printBanner()
		fmt.Println("┌─ AT COMMAND TERMINAL ───────────────────────┐")
		fmt.Println("│                                             │")
		fmt.Println("│  [1] Quick Commands                         │")
		fmt.Println("│  [2] Interactive AT Mode                    │")
		fmt.Println("│  [3] Send Custom Command                    │")
		fmt.Println("│                                             │")
		fmt.Println("│  [0] Back to Main Menu                      │")
		fmt.Println("│                                             │")
		fmt.Println("└─────────────────────────────────────────────┘")
		fmt.Print("\n╰─► Select: ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			interactiveQuickAT(scanner)
		case "2":
			fmt.Println("\n💻 Launching interactive AT mode (type 'quit' to exit)...\n")
			cmdAT([]string{"-i"})
			fmt.Println("\nPress Enter to continue...")
			scanner.Scan()
		case "3":
			fmt.Print("\n⌨️  Enter AT command: AT+")
			scanner.Scan()
			cmd := strings.TrimSpace(scanner.Text())
			if cmd != "" {
				fmt.Println()
				cmdAT([]string{"AT+" + cmd})
				fmt.Println("\nPress Enter...")
				scanner.Scan()
			}
		case "0", "back":
			return
		}
	}
}

func interactiveQuickAT(scanner *bufio.Scanner) {
	for {
		clearScreen()
		printBanner()
		fmt.Println("┌─ QUICK AT COMMANDS ─────────────────────────┐")
		fmt.Println("│                                             │")
		fmt.Println("│  [1] Check Signal (AT+CSQ)                  │")
		fmt.Println("│  [2] Check Temperature (AT+QTEMP)           │")
		fmt.Println("│  [3] Modem Info (ATI)                       │")
		fmt.Println("│  [4] Cell Info (AT+QENG)                    │")
		fmt.Println("│  [5] Network Registration (AT+CREG?)        │")
		fmt.Println("│  [6] Data Connection (AT+CGACT?)            │")
		fmt.Println("│  [7] Reset to Defaults (AT&F)               │")
		fmt.Println("│  [8] Restart Modem (AT+CFUN=1,1)            │")
		fmt.Println("│                                             │")
		fmt.Println("│  [0] Back                                   │")
		fmt.Println("│                                             │")
		fmt.Println("└─────────────────────────────────────────────┘")
		fmt.Print("\n╰─► Select: ")

		if !scanner.Scan() {
			return
		}

		commands := map[string]string{
			"1": "AT+CSQ",
			"2": "AT+QTEMP",
			"3": "ATI",
			"4": `AT+QENG="servingcell"`,
			"5": "AT+CREG?",
			"6": "AT+CGACT?",
			"7": "AT&F",
			"8": "AT+CFUN=1,1",
		}

		choice := strings.TrimSpace(scanner.Text())
		if choice == "0" || choice == "back" {
			return
		}

		if cmd, ok := commands[choice]; ok {
			fmt.Printf("\n📡 Sending: %s\n\n", cmd)
			cmdAT([]string{cmd})
			fmt.Println("\nPress Enter...")
			scanner.Scan()
		}
	}
}

func interactiveNetwork(scanner *bufio.Scanner) {
	for {
		clearScreen()
		printBanner()
		fmt.Println("┌─ NETWORK SETTINGS ──────────────────────────┐")
		fmt.Println("│                                             │")
		fmt.Println("│  [1] Show Current Status                    │")
		fmt.Println("│  [2] Set 5G SA Mode                         │")
		fmt.Println("│  [3] Set 5G NSA Mode                        │")
		fmt.Println("│  [4] Set 4G LTE Only                        │")
		fmt.Println("│  [5] Set Auto Mode                          │")
		fmt.Println("│  [6] Band Lock Settings                     │")
		fmt.Println("│  [7] Cell Lock                              │")
		fmt.Println("│                                             │")
		fmt.Println("│  [0] Back to Main Menu                      │")
		fmt.Println("│                                             │")
		fmt.Println("└─────────────────────────────────────────────┘")
		fmt.Print("\n╰─► Select: ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Println("\n📊 Current Status:\n")
			cmdStatus(nil)
			fmt.Println("\nPress Enter...")
			scanner.Scan()
		case "2":
			fmt.Println("\n📶 Setting 5G SA preferred...")
			cmdAT([]string{`AT+QNWPREFCFG="mode_pref",NR5G`})
			fmt.Println("✅ Done! Press Enter...")
			scanner.Scan()
		case "3":
			fmt.Println("\n📶 Setting 5G NSA mode...")
			cmdAT([]string{`AT+QNWPREFCFG="mode_pref",NR5G:LTE`})
			fmt.Println("✅ Done! Press Enter...")
			scanner.Scan()
		case "4":
			fmt.Println("\n📶 Setting 4G LTE only...")
			cmdAT([]string{`AT+QNWPREFCFG="mode_pref",LTE`})
			fmt.Println("✅ Done! Press Enter...")
			scanner.Scan()
		case "5":
			fmt.Println("\n📶 Setting auto mode...")
			cmdAT([]string{`AT+QNWPREFCFG="mode_pref",AUTO`})
			fmt.Println("✅ Done! Press Enter...")
			scanner.Scan()
		case "6":
			fmt.Println("\n📶 Band lock requires manual AT commands.")
			fmt.Println("Use: AT+QNWPREFCFG=\"lte_band\",<bands>")
			fmt.Println("Press Enter...")
			scanner.Scan()
		case "7":
			fmt.Println("\n📶 Cell lock:")
			fmt.Print("Enter EARFCN: ")
			scanner.Scan()
			earfcn := strings.TrimSpace(scanner.Text())
			fmt.Print("Enter PCI: ")
			scanner.Scan()
			pci := strings.TrimSpace(scanner.Text())
			if earfcn != "" && pci != "" {
				cmd := fmt.Sprintf(`AT+QNWLOCK="common/lte",1,%s,%s`, earfcn, pci)
				cmdAT([]string{cmd})
			}
			fmt.Println("Press Enter...")
			scanner.Scan()
		case "0", "back":
			return
		}
	}
}

func interactiveTools(scanner *bufio.Scanner) {
	for {
		clearScreen()
		printBanner()
		fmt.Println("┌─ TOOLS & UTILITIES ─────────────────────────┐")
		fmt.Println("│                                             │")
		fmt.Println("│  [1] Install OpenSSH Server                 │")
		fmt.Println("│  [2] Setup Entware (opkg)                   │")
		fmt.Println("│  [3] Install Wantastic SMS Tool             │")
		fmt.Println("│  [4] Install Tailscale VPN                  │")
		fmt.Println("│  [5] Apply CFUN Fix                         │")
		fmt.Println("│  [6] Set Root Password                      │")
		fmt.Println("│                                             │")
		fmt.Println("│  [0] Back to Main Menu                      │")
		fmt.Println("│                                             │")
		fmt.Println("└─────────────────────────────────────────────┘")
		fmt.Print("\n╰─► Select: ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Println("\n🔑 Installing OpenSSH...")
			installOpenSSH()
			fmt.Println("\n✅ OpenSSH installed! Press Enter...")
			scanner.Scan()
		case "2":
			fmt.Println("\n📦 Setting up Entware...")
			setupEntware()
			fmt.Println("\n✅ Entware ready! Press Enter...")
			scanner.Scan()
		case "3":
			fmt.Println("\n💬 Installing Wantastic...")
			installWantastic()
			fmt.Println("\n✅ Wantastic installed! Press Enter...")
			scanner.Scan()
		case "4":
			fmt.Println("\n🔒 Installing Tailscale...")
			installTailscale()
			fmt.Println("\n✅ Tailscale installed! Press Enter...")
			scanner.Scan()
		case "5":
			fmt.Println("\n🔧 Applying CFUN fix...")
			setupCFUNFix()
			fmt.Println("\n✅ CFUN fix applied! Press Enter...")
			scanner.Scan()
		case "6":
			fmt.Println("\n🔐 Setting root password...")
			run("passwd")
			fmt.Println("\n✅ Password set! Press Enter...")
			scanner.Scan()
		case "0", "back":
			return
		}
	}
}

func interactiveSystem() {
	clearScreen()
	printBanner()
	fmt.Println("┌─ SYSTEM INFORMATION ────────────────────────┐")
	fmt.Println()

	// CyberD version
	fmt.Printf("  CyberD Version:     %s\n", Version)

	// Install path
	fmt.Printf("  Install Path:       %s\n", InstallDir)

	// Check if installed
	if fileExists(InstallDir + "/cyberd") {
		fmt.Println("  Installation:       ✅ Installed")
	} else {
		fmt.Println("  Installation:       ❌ Not installed")
	}

	// Daemon status
	if isDaemonRunning() {
		fmt.Println("  AT Queue Daemon:    🟢 Running")
	} else {
		fmt.Println("  AT Queue Daemon:    🔴 Stopped")
	}

	// Web panel status
	out, _ := exec.Command("systemctl", "is-active", "cyberd-web").Output()
	if strings.TrimSpace(string(out)) == "active" {
		fmt.Println("  Web Panel:          🟢 Running on :8080")
	} else {
		fmt.Println("  Web Panel:          🔴 Stopped")
	}

	// Entware
	if fileExists("/opt/bin/opkg") {
		fmt.Println("  Entware:            ✅ Installed")
	} else {
		fmt.Println("  Entware:            ❌ Not installed")
	}

	// OpenSSH
	if fileExists("/opt/sbin/sshd") {
		fmt.Println("  OpenSSH:            ✅ Installed")
	} else {
		fmt.Println("  OpenSSH:            ❌ Not installed")
	}

	// Tailscale
	if fileExists("/usrdata/tailscale/tailscale") {
		fmt.Println("  Tailscale:          ✅ Installed")
	} else {
		fmt.Println("  Tailscale:          ❌ Not installed")
	}

	fmt.Println()
	fmt.Println("└─────────────────────────────────────────────┘")
	fmt.Println("\nPress Enter to continue...")
	bufio.NewScanner(os.Stdin).Scan()
}

// UI Helpers

func printBanner() {
	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║                                                           ║")
	fmt.Println("║   ██████╗██╗   ██╗██████╗ ███████╗██████╗ ██████╗        ║")
	fmt.Println("║  ██╔════╝╚██╗ ██╔╝██╔══██╗██╔════╝██╔══██╗██╔══██╗       ║")
	fmt.Println("║  ██║      ╚████╔╝ ██████╔╝█████╗  ██║  ██║██████╔╝       ║")
	fmt.Println("║  ██║       ╚██╔╝  ██╔══██╗██╔══╝  ██║  ██║██╔══██╗       ║")
	fmt.Println("║  ╚██████╗   ██║   ██████╔╝███████╗██████╔╝██████╔╝       ║")
	fmt.Println("║   ╚═════╝   ╚═╝   ╚═════╝ ╚══════╝╚═════╝ ╚═════╝        ║")
	fmt.Println("║                                                           ║")
	fmt.Printf("║   All-in-One Toolkit v%-18s           ║\n", Version)
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()
}

func printMainMenu() {
	fmt.Println("┌─ MAIN MENU ─────────────────────────────────┐")
	fmt.Println("│                                             │")
	fmt.Println("│  [1] 📦 Installation & Setup                │")
	fmt.Println("│  [2] 🔄 Service Management                  │")
	fmt.Println("│  [3] 📡 AT Commands                         │")
	fmt.Println("│  [4] 🌐 Network Settings                    │")
	fmt.Println("│  [5] 🛠️  Tools & Utilities                  │")
	fmt.Println("│  [6] ℹ️  System Information                 │")
	fmt.Println("│                                             │")
	fmt.Println("│  [0] 🚪 Exit                                │")
	fmt.Println("│                                             │")
	fmt.Println("└─────────────────────────────────────────────┘")
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
	// Fallback for non-ANSI terminals
	fmt.Print("\033c")
}

func isTerminal() bool {
	fileInfo, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}

// Helper functions

func Info(format string, args ...interface{}) {
	fmt.Printf("[INFO] "+format+"\n", args...)
}

func Warn(format string, args ...interface{}) {
	fmt.Printf("[WARN] "+format+"\n", args...)
}

func Error(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "[ERR] "+format+"\n", args...)
}

func run(name string, args ...string) error {
	if *verbose {
		fmt.Printf("[EXEC] %s %s\n", name, strings.Join(args, " "))
	}
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func cp(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0755)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isPipe() bool {
	stat, _ := os.Stdin.Stat()
	return (stat.Mode() & os.ModeCharDevice) == 0
}

func isDaemonRunning() bool {
	_, err := os.Stat(atqueue.SocketPath)
	if err != nil {
		// Try to connect
		conn, err := net.Dial("unix", atqueue.SocketPath)
		if err != nil {
			return false
		}
		conn.Close()
	}
	return true
}

// Installation helpers

func installService() {
	service := `[Unit]
Description=CyberD AT Queue Daemon
After=network.target

[Service]
Type=simple
ExecStart=/usrdata/cyberd/cyberd run-daemon
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/cyberd.service", []byte(service), 0644)
}

func installDaemonService() {
	installService()
	run("systemctl", "daemon-reload")
	Info("Daemon service installed")
	Info("Start with: cyberd daemon start")
	Info("Enable with: cyberd daemon enable")
}

func installWebService() {
	service := `[Unit]
Description=CyberD Web Panel
After=network.target cyberd.service
Wants=cyberd.service

[Service]
Type=simple
ExecStart=/usrdata/cyberd/cyberd web start
WorkingDirectory=/usrdata/cyberd
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/cyberd-web.service", []byte(service), 0644)
}

func setupSerialBridges() {
	Info("Setting up serial bridges...")

	// Create socat services for /dev/ttyOUT and /dev/ttyOUT2
	service1 := `[Unit]
Description=Socat Bridge /dev/smd7 -> /dev/ttyOUT
After=network.target

[Service]
Type=simple
ExecStart=/usrdata/cyberd/socat -d -d pty,raw,echo=0,link=/dev/ttyOUT tcp:localhost:12345
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/socat-ttyout.service", []byte(service1), 0644)

	service2 := `[Unit]
Description=Socat Bridge /dev/smd11 -> /dev/ttyOUT2
After=network.target

[Service]
Type=simple
ExecStart=/usrdata/cyberd/socat -d -d pty,raw,echo=0,link=/dev/ttyOUT2 tcp:localhost:12346
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/socat-ttyout2.service", []byte(service2), 0644)
}

func setupCFUNFix() {
	Info("Creating CFUN fix service...")

	// Create CFUN fix script
	script := `#!/bin/sh
# CFUN Fix - Wait for modem to be ready, then set CFUN=1

sleep 30

# Wait for AT port
for i in $(seq 1 30); do
    if [ -e /dev/smd7 ]; then
        break
    fi
    sleep 1
done

# Send CFUN=1
echo -e "AT+CFUN=1\r" > /dev/smd7
sleep 1
echo -e "AT+CFUN=1\r" > /dev/smd11

# Log
logger -t cyberd-cfun-fix "CFUN fix applied"
`
	os.WriteFile(InstallDir+"/cfun-fix.sh", []byte(script), 0755)

	// Create systemd service
	service := `[Unit]
Description=CyberD CFUN Fix
After=network.target

[Service]
Type=oneshot
ExecStart=/usrdata/cyberd/cfun-fix.sh
RemainAfterExit=yes

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/cyberd-cfun-fix.service", []byte(service), 0644)
	run("systemctl", "daemon-reload")
	run("systemctl", "enable", "cyberd-cfun-fix")
	Info("CFUN fix service installed")
}

func installOpenSSH() {
	Info("Installing OpenSSH server...")

	// Check if already installed
	if fileExists("/opt/sbin/sshd") {
		Info("OpenSSH already installed")
		return
	}

	// Need entware for OpenSSH
	if !fileExists("/opt/bin/opkg") {
		Info("Entware required. Setting up...")
		setupEntware()
	}

	// Install OpenSSH
	run("/opt/bin/opkg", "update")
	run("/opt/bin/opkg", "install", "openssh-server-pam")

	// Generate host keys
	Info("Generating SSH host keys...")
	run("/opt/bin/ssh-keygen", "-A")

	// Create sshd config for root login
	sshConfig := `PermitRootLogin yes
PasswordAuthentication yes
ChallengeResponseAuthentication no
UsePAM yes
Subsystem sftp /opt/lib/sftp-server
`
	os.WriteFile("/opt/etc/ssh/sshd_config", []byte(sshConfig), 0644)

	// Create systemd service
	service := `[Unit]
Description=OpenSSH server
After=network.target

[Service]
Type=forking
ExecStart=/opt/sbin/sshd
ExecReload=/opt/bin/kill -HUP $MAINPID
Restart=on-failure

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/sshd.service", []byte(service), 0644)
	run("systemctl", "daemon-reload")
	run("systemctl", "enable", "sshd")

	Info("OpenSSH installed. Set password with: passwd")
	Info("Start with: systemctl start sshd")
}

func setupEntware() {
	Info("Setting up Entware...")

	if fileExists("/opt/bin/opkg") {
		Info("Entware already installed")
		return
	}

	// Create /opt directory
	os.MkdirAll("/usrdata/opt", 0755)
	os.Symlink("/usrdata/opt", "/opt")

	// Download and install Entware
	Info("Downloading Entware installer...")
	installer := "/tmp/entware-install.sh"
	download("http://bin.entware.net/armv7sf-k3.2/installer/generic.sh", installer)
	os.Chmod(installer, 0755)

	Info("Running Entware installer...")
	run("/bin/sh", installer)

	// Setup profile
	profile := `
# Entware profile
[ -f /opt/etc/profile ] && . /opt/etc/profile
export PATH=/opt/bin:/opt/sbin:$PATH
`
	os.WriteFile("/etc/profile.d/entware.sh", []byte(profile), 0644)

	// Create systemd service for Entware init
	service := `[Unit]
Description=Entware init
After=local-fs.target

[Service]
Type=oneshot
ExecStart=/opt/etc/init.d/rc.unslung start
RemainAfterExit=yes

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/entware.service", []byte(service), 0644)
	run("systemctl", "daemon-reload")
	run("systemctl", "enable", "entware")

	Info("Entware installed. Run 'opkg update' to update package list")
}

func installWebPanel() {
	Info("Installing CyberAntennas web panel...")

	// Copy web files (embedded in binary, extracted at runtime)
	// The web server serves from embedded files
	Info("Web panel embedded in binary")
	Info("Access at: http://192.168.225.1:8080")
}

func installWantastic() {
	Info("Installing wantastic SMS/AT tool...")

	wantasticDir := "/usrdata/wantastic"
	if fileExists(wantasticDir + "/wantastic.sh") {
		Info("Wantastic already installed")
		return
	}

	os.MkdirAll(wantasticDir, 0755)

	// Create wantastic script
	script := `#!/bin/sh
# Wantastic - SMS and AT command tool for Quectel modems

DEVICE="/dev/ttyOUT2"
LOGFILE="/usrdata/wantastic/wantastic.log"

log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1" | tee -a "$LOGFILE"
}

send_at() {
    echo -e "$1\r" > "$DEVICE"
    sleep 0.5
    cat "$DEVICE"
}

case "$1" in
    sms)
        # Send SMS: wantastic sms <number> <message>
        NUMBER="$2"
        MESSAGE="$3"
        log "Sending SMS to $NUMBER"
        send_at "AT+CMGF=1"
        send_at "AT+CMGS=\"$NUMBER\""
        echo -e "$MESSAGE\x1a" > "$DEVICE"
        log "SMS sent"
        ;;
    at)
        # Send AT command: wantastic at <command>
        log "AT: $2"
        send_at "$2"
        ;;
    listen)
        # Listen for incoming SMS
        log "Starting SMS listener..."
        send_at "AT+CMGF=1"
        send_at "AT+CNMI=2,1,0,0,0"
        while true; do
            if grep -q "+CMTI:" "$DEVICE" 2>/dev/null; then
                log "New SMS received"
                # Extract and read SMS
            fi
            sleep 1
        done
        ;;
    *)
        echo "Usage: wantastic <sms|at|listen> [args...]"
        echo "  wantastic sms <number> <message>  - Send SMS"
        echo "  wantastic at <command>            - Send AT command"
        echo "  wantastic listen                  - Listen for SMS"
        ;;
esac
`
	os.WriteFile(wantasticDir+"/wantastic.sh", []byte(script), 0755)

	// Create symlink
	os.Symlink(wantasticDir+"/wantastic.sh", "/usr/bin/wantastic")

	// Create systemd service
	service := `[Unit]
Description=Wantastic SMS/AT Listener
After=network.target

[Service]
Type=simple
ExecStart=/usrdata/wantastic/wantastic.sh listen
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/wantastic.service", []byte(service), 0644)
	run("systemctl", "daemon-reload")
	run("systemctl", "enable", "wantastic")

	Info("Wantastic installed!")
	Info("Usage: wantastic sms <number> <message>")
	Info("       wantastic at <command>")
	Info("Start listener: systemctl start wantastic")
}

func removeWantastic() {
	Info("Removing wantastic...")
	run("systemctl", "stop", "wantastic")
	run("systemctl", "disable", "wantastic")
	os.Remove("/lib/systemd/system/wantastic.service")
	os.Remove("/usr/bin/wantastic")
	os.RemoveAll("/usrdata/wantastic")
	run("systemctl", "daemon-reload")
	Info("Wantastic removed")
}

func installTailscale() {
	Info("Installing Tailscale VPN...")

	tsDir := "/usrdata/tailscale"
	if fileExists(tsDir + "/tailscale") {
		Info("Tailscale already installed")
		Info("Run 'tailscale up' to connect")
		return
	}

	os.MkdirAll(tsDir, 0755)
	os.MkdirAll("/var/run/tailscale", 0755)

	// Detect architecture
	arch := "arm"
	Info("Downloading Tailscale for %s...", arch)

	// Download Tailscale static binaries
	version := "1.56.1"
	baseURL := fmt.Sprintf("https://pkgs.tailscale.com/stable/tailscale_%s_%s", version, arch)

	// Download and extract
	tmpDir := "/tmp/tailscale-install"
	os.MkdirAll(tmpDir, 0755)

	Info("Downloading tailscaled...")
	download(fmt.Sprintf("%s/tailscaled", baseURL), tsDir+"/tailscaled")
	download(fmt.Sprintf("%s/tailscale", baseURL), tsDir+"/tailscale")

	os.Chmod(tsDir+"/tailscaled", 0755)
	os.Chmod(tsDir+"/tailscale", 0755)

	// Create systemd service for tailscaled
	service := `[Unit]
Description=Tailscale mesh VPN daemon
After=network.target

[Service]
Type=notify
ExecStart=/usrdata/tailscale/tailscaled -socket /var/run/tailscale/tailscaled.sock
ExecStopPost=/usrdata/tailscale/tailscale --socket /var/run/tailscale/tailscaled.sock down
Restart=on-failure
RestartSec=10
StateDirectory=tailscale
StateDirectoryMode=0750
CacheDirectory=tailscale
CacheDirectoryMode=0750

[Install]
WantedBy=multi-user.target
`
	os.WriteFile("/lib/systemd/system/tailscaled.service", []byte(service), 0644)

	// Create wrapper script for tailscale CLI
	wrapper := `#!/bin/sh
exec /usrdata/tailscale/tailscale --socket /var/run/tailscale/tailscaled.sock "$@"
`
	os.WriteFile("/usr/bin/tailscale", []byte(wrapper), 0755)

	run("systemctl", "daemon-reload")
	run("systemctl", "enable", "tailscaled")

	Info("Tailscale installed!")
	Info("Start with: systemctl start tailscaled")
	Info("Then run: tailscale up")
	Info("Check status: tailscale status")
}

func removeTailscale() {
	Info("Removing Tailscale...")
	run("systemctl", "stop", "tailscaled")
	run("systemctl", "disable", "tailscaled")
	os.Remove("/lib/systemd/system/tailscaled.service")
	os.Remove("/usr/bin/tailscale")
	os.RemoveAll("/usrdata/tailscale")
	run("systemctl", "daemon-reload")
	Info("Tailscale removed")
}

func download(url, dest string) error {
	return run("wget", "-O", dest, url)
}

package service

import (
	"fmt"
	"html"
	"path/filepath"
	"strings"
)

// Status is a read-only snapshot of a service registration.
type Status struct {
	Installed  bool   `json:"installed"`
	Active     bool   `json:"active"`
	Background bool   `json:"background"`
	Version    string `json:"version,omitempty"`
}

// Path returns the service executable under the protected install directory.
func (s Spec) Path() string { return filepath.Join(s.BinDir, s.Executable) }

// SocketUnit describes an on-demand listener whose handler authorizes every connection.
func (s Spec) SocketUnit() string {
	if s.Socket == "" {
		return ""
	}
	return fmt.Sprintf(`[Unit]
Description=%s (socket)

[Socket]
ListenStream=%s
SocketMode=0666
DirectoryMode=0755
RemoveOnStop=yes

[Install]
WantedBy=sockets.target
`, s.Description, s.Socket)
}

// ServiceUnit renders the network dependency and either socket activation or a persistent service.
// Inputs: all names and command arguments must be fixed host configuration.
func (s Spec) ServiceUnit() string {
	var b strings.Builder
	fmt.Fprintf(&b, "[Unit]\nDescription=%s\n", s.Description)
	if s.Documentation != "" {
		fmt.Fprintf(&b, "Documentation=%s\n", s.Documentation)
	}
	if s.Socket != "" {
		fmt.Fprintf(&b, "Requires=%s.socket\nAfter=%s.socket network-online.target\n", s.Name, s.Name)
	} else {
		b.WriteString("After=network-online.target\n")
	}
	b.WriteString("Wants=network-online.target\n\n[Service]\nType=simple\n")
	fmt.Fprintf(&b, "ExecStart=%s run --host helper", s.Path())
	if s.IdleExit != "" {
		fmt.Fprintf(&b, " --idle-exit %s", s.IdleExit)
	}
	b.WriteByte('\n')
	if s.ExecStopPost != "" {
		fmt.Fprintf(&b, "ExecStopPost=%s %s\n", s.Path(), s.ExecStopPost)
	}
	if s.Socket != "" {
		fmt.Fprintf(&b, "Restart=on-failure\nRestartSec=3\nLimitNOFILE=65536\nNoNewPrivileges=yes\nProtectSystem=full\nReadWritePaths=%s\nPrivateTmp=yes\n", s.BinDir)
	} else {
		fmt.Fprintf(&b, "Restart=always\nRestartSec=1\nRuntimeDirectory=%s\nRuntimeDirectoryMode=0755\n", s.Name)
	}
	fmt.Fprintf(&b, "StateDirectory=%s\nStateDirectoryMode=0700\n\n[Install]\nWantedBy=multi-user.target\n", s.Name)
	return b.String()
}

// AgentUnit attaches the optional user agent to each graphical login session.
func (s Spec) AgentUnit() string {
	if s.AgentSocket == "" {
		return ""
	}
	return fmt.Sprintf(`[Unit]
Description=%s session agent
PartOf=graphical-session.target
After=graphical-session.target

[Service]
ExecStart=%s agent --socket %s
Restart=always
RestartSec=2

[Install]
WantedBy=graphical-session.target
`, s.DisplayName, s.Path(), s.AgentSocket)
}

// Plist constructs launchd arguments as separate XML values, preserving paths with spaces.
// Notes: extra is static plist configuration provided by the application.
func Plist(label string, args []string, extra string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
`)
	fmt.Fprintf(&b, "<key>Label</key><string>%s</string>\n<key>ProgramArguments</key><array>\n", html.EscapeString(label))
	for _, arg := range args {
		fmt.Fprintf(&b, "<string>%s</string>\n", html.EscapeString(arg))
	}
	b.WriteString("</array>\n<key>RunAtLoad</key><true/>\n<key>KeepAlive</key><true/>\n")
	b.WriteString(extra)
	b.WriteString("\n</dict></plist>\n")
	return b.String()
}

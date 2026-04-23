package hammerdb

import (
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"
)

// DefaultInstallDir is where HammerDB is installed on the remote server if not specified
const DefaultInstallDir = "~/.pgmark/hammerdb"

// RemoteConfig holds SSH connection details for running HammerDB on the target server
type RemoteConfig struct {
	Host       string
	Port       int
	User       string
	Password   string
	KeyPath    string // optional — SSH key path
	InstallDir string // where to install HammerDB on the remote server
}

// RemoteClient wraps an SSH connection
type RemoteClient struct {
	client     *ssh.Client
	cfg        RemoteConfig
	installDir string
}

// NewRemoteClient connects to the target server via SSH
func NewRemoteClient(cfg RemoteConfig) (*RemoteClient, error) {
	var authMethods []ssh.AuthMethod

	if cfg.Password != "" {
		authMethods = append(authMethods, ssh.Password(cfg.Password))
	}

	sshCfg := &ssh.ClientConfig{
		User:            cfg.User,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // TODO: strict host key checking in v1.1
	}

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	client, err := ssh.Dial("tcp", addr, sshCfg)
	if err != nil {
		return nil, fmt.Errorf("SSH connection to %s failed: %w", addr, err)
	}

	installDir := cfg.InstallDir
	if installDir == "" {
		installDir = DefaultInstallDir
	}

	return &RemoteClient{client: client, cfg: cfg, installDir: installDir}, nil
}

// Close closes the SSH connection
func (r *RemoteClient) Close() {
	r.client.Close()
}

// Run executes a command on the remote server and returns stdout+stderr
func (r *RemoteClient) Run(cmd string) (string, error) {
	session, err := r.client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	var out strings.Builder
	session.Stdout = &out
	session.Stderr = &out

	if err := session.Run(cmd); err != nil {
		return out.String(), fmt.Errorf("remote command failed: %w\noutput: %s", err, out.String())
	}

	return out.String(), nil
}

// EnsureInstalledRemote installs HammerDB on the remote server if not already present.
// It verifies the installed binary is actually executable (correct arch) and reinstalls if not.
func EnsureInstalledRemote(r *RemoteClient) error {
	hammerPath := fmt.Sprintf("%s/HammerDB-%s", r.installDir, Version)

	// check if already installed AND executable
	out, _ := r.Run(fmt.Sprintf(
		"test -f %s/hammerdbcli && %s/bin/tclsh8.6 --version 2>/dev/null && echo ok || echo bad",
		hammerPath, hammerPath))
	if strings.Contains(out, "ok") {
		return nil
	}
	// if installed but wrong arch — wipe and reinstall
	if strings.Contains(out, "bad") {
		fmt.Println("  Detected wrong HammerDB architecture — reinstalling...")
		r.Run(fmt.Sprintf("rm -rf %s", hammerPath))
	}

	fmt.Printf("  HammerDB %s not found — installing to %s...\n", Version, r.installDir)

	// detect server architecture
	archOut, err := r.Run("uname -m")
	if err != nil {
		return fmt.Errorf("failed to detect server architecture: %w", err)
	}
	arch := strings.TrimSpace(archOut)
	downloadURL := linuxURLForArch(arch)
	fmt.Printf("  Detected architecture: %s\n", arch)

	cmds := []string{
		fmt.Sprintf("mkdir -p %s", r.installDir),
		fmt.Sprintf("curl -fsSL '%s' -o /tmp/hammerdb.tar.gz", downloadURL),
		fmt.Sprintf("tar -xzf /tmp/hammerdb.tar.gz -C %s", r.installDir),
		"rm /tmp/hammerdb.tar.gz",
	}

	for _, cmd := range cmds {
		if out, err := r.Run(cmd); err != nil {
			return fmt.Errorf("remote install failed: %w\n%s", err, out)
		}
	}

	fmt.Printf("  ✓ HammerDB %s installed to %s\n", Version, r.installDir)
	return nil
}

// RemoteBinaryDir returns the HammerDB directory on the remote server
func (r *RemoteClient) RemoteBinaryDir() string {
	return fmt.Sprintf("%s/HammerDB-%s", r.installDir, Version)
}

// linuxURLForArch returns the correct HammerDB download URL for the server architecture
func linuxURLForArch(arch string) string {
	switch arch {
	case "aarch64", "arm64":
		// HammerDB has no ARM64 binary — caller should fall back to pgbench
		return ""
	default:
		return LinuxURL
	}
}

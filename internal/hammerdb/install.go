package hammerdb

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const (
	Version     = "4.11"
	InstallDir  = "/opt/pgmark/hammerdb"
	LinuxURL    = "https://github.com/TPC-Council/HammerDB/releases/download/v4.11/HammerDB-4.11-Linux.tar.gz"
	MacURL      = "https://github.com/TPC-Council/HammerDB/releases/download/v4.11/HammerDB-4.11-Linux.tar.gz"
)

// EnsureInstalled checks if HammerDB is installed and installs it silently if not
func EnsureInstalled() error {
	if isInstalled() {
		return nil
	}

	fmt.Printf("  HammerDB %s not found — installing to %s...\n", Version, InstallDir)

	if err := os.MkdirAll(InstallDir, 0755); err != nil {
		// fallback to home dir if /opt not writable
		homeDir, _ := os.UserHomeDir()
		installDir := filepath.Join(homeDir, ".pgmark", "hammerdb")
		if err2 := os.MkdirAll(installDir, 0755); err2 != nil {
			return fmt.Errorf("cannot create install directory: %w", err2)
		}
	}

	url := downloadURL()
	tarPath := filepath.Join(os.TempDir(), fmt.Sprintf("hammerdb-%s.tar.gz", Version))

	if err := downloadFile(tarPath, url); err != nil {
		return fmt.Errorf("failed to download HammerDB: %w", err)
	}
	defer os.Remove(tarPath)

	installPath := resolveInstallDir()
	if err := extract(tarPath, installPath); err != nil {
		return fmt.Errorf("failed to extract HammerDB: %w", err)
	}

	fmt.Printf("  ✓ HammerDB %s installed to %s\n", Version, installPath)
	return nil
}

// BinaryPath returns the path to the HammerDB CLI binary (headless, no Tcl/Tk required)
func BinaryPath() string {
	return filepath.Join(resolveInstallDir(), fmt.Sprintf("HammerDB-%s", Version), "hammerdbcli")
}

func isInstalled() bool {
	_, err := os.Stat(BinaryPath())
	return err == nil
}

func resolveInstallDir() string {
	if _, err := os.Stat("/opt/pgmark"); err == nil {
		return "/opt/pgmark/hammerdb"
	}
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".pgmark", "hammerdb")
}

func downloadURL() string {
	if runtime.GOOS == "darwin" {
		return MacURL
	}
	return LinuxURL
}

func downloadFile(dest, url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %s", resp.Status)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	fmt.Print("  Downloading")
	_, err = io.Copy(out, resp.Body)
	fmt.Println(" ✓")
	return err
}

func extract(tarPath, destDir string) error {
	cmd := exec.Command("tar", "-xzf", tarPath, "-C", destDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

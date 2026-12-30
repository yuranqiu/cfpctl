package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/yuranqiu/cfpctl/internal/local"
	"github.com/yuranqiu/cfpctl/internal/store"
)

const archiveURL = "https://codeload.github.com/yuranqiu/cfpctl-data/zip/refs/heads/main"

var updateCmd = &cobra.Command{
	Use: "update", Short: "Download and validate one complete snapshot of cfpctl-data",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		force, _ := cmd.Flags().GetBool("force")
		return updateData(filepath.Join(dir, "cfpctl", store.CacheName), archiveURL, force)
	},
}

func updateData(path, url string, force bool) error {
	previous, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if info, err := os.Stat(path); !force && err == nil && time.Since(info.ModTime()) < 24*time.Hour && time.Since(info.ModTime()) >= 0 {
		if _, err := store.OpenArchive(previous); err == nil {
			fmt.Println("Data checked within 24 hours. Use --force to refresh.")
			return nil
		}
	}
	client := http.Client{Timeout: 60 * time.Second}
	response, err := client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading conference data: HTTP %d", response.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, store.MaxBytes+1))
	if err != nil {
		return err
	}
	if _, err := store.OpenArchive(raw); err != nil {
		return fmt.Errorf("validating downloaded data: %w", err)
	}
	if err := local.Replace(path, previous, raw); err != nil {
		return err
	}
	fmt.Println("Updated conference data:", path)
	return nil
}

func init() {
	updateCmd.Flags().Bool("force", false, "Force update even if recently updated")
	rootCmd.AddCommand(updateCmd)
}

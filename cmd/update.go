package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const updateCheckTimeout = 10 * time.Second

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Check for a newer version of WinPurge",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Current version: v%s\n", Version)
		fmt.Println("Checking for updates...")

		ctx, cancel := context.WithTimeout(context.Background(), updateCheckTimeout)
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet,
			"https://api.github.com/repos/andausman/winpurge/releases/latest", nil)
		if err != nil {
			return fmt.Errorf("build request: %w", err)
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "winpurge/"+Version)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Errorf("reach GitHub: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("read response: %w", err)
		}

		var release struct {
			TagName string `json:"tag_name"`
			HTMLURL string `json:"html_url"`
		}
		if err := json.Unmarshal(body, &release); err != nil || release.TagName == "" {
			return fmt.Errorf("parse release info — check %s manually",
				"https://github.com/andausman/winpurge/releases")
		}

		latest := strings.TrimPrefix(release.TagName, "v")
		if latest == Version {
			fmt.Println("You're up to date.")
			return nil
		}

		fmt.Printf("New version available: %s\n", release.TagName)
		fmt.Printf("Download: %s\n", release.HTMLURL)
		fmt.Println()
		fmt.Println("Replace your winpurge.exe with the latest binary from the link above.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

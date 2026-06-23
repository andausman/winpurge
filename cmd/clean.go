package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/andausman/winpurge/cleaner"
	"github.com/andausman/winpurge/internal/admin"
	"github.com/andausman/winpurge/output"
	"github.com/andausman/winpurge/scanner"
	"github.com/spf13/cobra"
)

var (
	cleanYes    bool
	cleanDryRun bool
	cleanJSON   bool
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Scan and delete all found items",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := scanner.Scan(admin.IsAdmin())
		if err != nil {
			return err
		}
		output.PrintScanResult(result, os.Stdout)

		if !cleanYes {
			fmt.Print("\nProceed with deletion? [y/N] ")
			reader := bufio.NewReader(os.Stdin)
			line, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("read confirmation: %w", err)
			}
			if strings.ToLower(strings.TrimSpace(line)) != "y" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		var items []scanner.FileEntry
		for _, cat := range result.Categories {
			items = append(items, cat.Items...)
		}

		if cleanDryRun {
			fmt.Printf("\n[dry-run] Would delete %d items\n", len(items))
			return nil
		}

		purgeResult, err := cleaner.Purge(items)
		if err != nil {
			return err
		}

		fmt.Println()
		if cleanJSON {
			data, err := output.JSONPurgeResult(purgeResult)
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		}
		output.PrintPurgeResult(purgeResult, os.Stdout)
		return nil
	},
}

func init() {
	cleanCmd.Flags().BoolVar(&cleanYes, "yes", false, "skip confirmation prompt")
	cleanCmd.Flags().BoolVar(&cleanDryRun, "dry-run", false, "simulate without deleting")
	cleanCmd.Flags().BoolVar(&cleanJSON, "json", false, "output result as JSON")
	rootCmd.AddCommand(cleanCmd)
}

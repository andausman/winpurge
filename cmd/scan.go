package cmd

import (
	"fmt"
	"os"

	"github.com/andausman/winpurge/internal/admin"
	"github.com/andausman/winpurge/output"
	"github.com/andausman/winpurge/scanner"
	"github.com/spf13/cobra"
)

var scanJSON bool

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan disk and print a report (no deletion)",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := scanner.Scan(admin.IsAdmin())
		if err != nil {
			return err
		}
		if scanJSON {
			data, err := output.JSONScanResult(result)
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		}
		output.PrintScanResult(result, os.Stdout)
		return nil
	},
}

func init() {
	scanCmd.Flags().BoolVar(&scanJSON, "json", false, "output as JSON")
	rootCmd.AddCommand(scanCmd)
}

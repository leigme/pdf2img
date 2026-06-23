package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var pdfPath string

var rootCmd = &cobra.Command{
	Use:   "pdf2img",
	Short: "Convert PDF pages to images",
	RunE: func(cmd *cobra.Command, args []string) error {
		targetFile := pdfPath

		// If no path is provided, find the first PDF in the current directory
		if targetFile == "" {
			files, err := filepath.Glob("*.pdf")
			if err != nil {
				return fmt.Errorf("failed to scan directory: %w", err)
			}
			if len(files) == 0 {
				return fmt.Errorf("no PDF files found in the current directory")
			}
			targetFile = files[0]
		}

		// Check if file exists
		if _, err := os.Stat(targetFile); os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", targetFile)
		}

		// Create output directory name (filename without extension)
		outputDir := strings.TrimSuffix(filepath.Base(targetFile), filepath.Ext(targetFile))
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", outputDir, err)
		}

		// Use pdftoppm to convert PDF pages to PNG
		// -png: output format is png
		// This will create prefix-1.png, prefix-2.png...
		prefix := filepath.Join(outputDir, "page")
		execCmd := exec.Command("pdftoppm", "-png", targetFile, prefix)
		output, err := execCmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to run pdftoppm: %w, output: %s", err, string(output))
		}

		fmt.Println("Conversion completed successfully!")
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&pdfPath, "path", "p", "", "Path to the PDF file (optional)")
}

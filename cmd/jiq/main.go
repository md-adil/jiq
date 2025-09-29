package main

import (
	"fmt"
	"os"

	"github.com/md-adil/jiq/internal/processor"
	"github.com/spf13/cobra"
)

var (
	version = "0.1.0"

	// Command line flags
	jsonFlag      bool
	yamlFlag      bool
	csvFlag       bool
	htmlFlag      bool
	fileFlag      bool
	textFlag      bool
	recursiveFlag bool
	printFormat   string
	saveFile      string
)

var rootCmd = &cobra.Command{
	Use:   "jiq [filename] [query]",
	Short: "Javascript Inline Query - Use existing javascript knowledge to query or modify data",
	Long: `Javascript Inline Query (jiq) a command line tool.
Use existing javascript knowledge to query or modify almost any type data, files and directory.

Full documentation https://md-adil.github.io/jiq/`,
	Version: version,
	Args:    cobra.MaximumNArgs(2),
	RunE:    runCommand,
}

func init() {
	rootCmd.Flags().BoolVar(&jsonFlag, "json", false, "tell the program it's json content")
	rootCmd.Flags().BoolVarP(&recursiveFlag, "recursive", "r", false, "recursive files")
	rootCmd.Flags().BoolVar(&textFlag, "text", false, "tell the program it's text content")
	rootCmd.Flags().BoolVar(&yamlFlag, "yaml", false, "tell the program it's yaml content")
	rootCmd.Flags().BoolVar(&htmlFlag, "html", false, "tell the program it's html content")
	rootCmd.Flags().BoolVar(&fileFlag, "file", false, "tell the program it's file type")
	rootCmd.Flags().BoolVar(&csvFlag, "csv", false, "tell the program it's csv type")
	rootCmd.Flags().StringVar(&printFormat, "print", "", "printer format (table)")
	rootCmd.Flags().StringVar(&saveFile, "save", "", "save output to a file")
}

func runCommand(cmd *cobra.Command, args []string) error {
	isPiped := !isTerminal(os.Stdin)

	var filename, query string

	if isPiped {
		if len(args) > 0 {
			query = args[0]
		} else {
			query = "$"
		}
	} else {
		if len(args) > 0 {
			filename = args[0]
		} else {
			filename = "."
		}
		if len(args) > 1 {
			query = args[1]
		} else {
			query = "$"
		}
	}

	// Create processor with flags
	config := processor.Config{
		JSONFlag:      jsonFlag,
		YAMLFlag:      yamlFlag,
		CSVFlag:       csvFlag,
		HTMLFlag:      htmlFlag,
		FileFlag:      fileFlag,
		TextFlag:      textFlag,
		RecursiveFlag: recursiveFlag,
	}

	proc := processor.New(config)

	// Read data
	var data any
	var err error

	if isPiped {
		data, err = proc.ReadFromStdin()
	} else {
		data, err = proc.ReadFromPath(filename)
	}

	if err != nil {
		return fmt.Errorf("failed to read data: %w", err)
	}

	// Process query
	result, err := proc.ExecuteQuery(data, query)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	if saveFile != "" {
		return proc.SaveToFile(result, saveFile)
	}

	return proc.PrintResult(result, printFormat)
}

func isTerminal(f *os.File) bool {
	stat, _ := f.Stat()
	return (stat.Mode() & os.ModeCharDevice) != 0
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"gitlab.com/yoni-gofman/monocle/pkg/rubyhash"
	"gopkg.in/yaml.v3"
)

var convertCmd = &cobra.Command{
	Use:   "convert",
	Short: "Convert YAML from stdin to Ruby Hash format",
	Long:  `Reads YAML from standard input and outputs a Ruby Hash formatted string, suitable for the --include flag.`,
	Run: func(cmd *cobra.Command, args []string) {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}

		var data interface{}
		if err := yaml.Unmarshal(input, &data); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing YAML: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(rubyhash.ToRuby(data))
	},
}

func init() {
	rootCmd.AddCommand(convertCmd)
}

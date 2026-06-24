package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	outputFormat string
	debug        bool
	version      = "dev"
	rootCmd      = newRootCommand()
)

func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rideclaw",
		Short: "RideClaw Open API command line tool",
		Long:  "Call RideClaw Open API endpoints from a terminal using Bearer Token authentication.",
	}
	cmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "table", "output format: table|json|yaml")
	cmd.PersistentFlags().BoolVar(&debug, "debug", false, "print request and response debug logs")

	cmd.AddCommand(versionCommand())
	cmd.AddCommand(loginCommand())
	cmd.AddCommand(flightCommand())
	cmd.AddCommand(hotelCommand())
	cmd.AddCommand(busCommand())
	cmd.AddCommand(orderCommand())
	return cmd
}

func versionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "rideclaw version %s\n", version)
		},
	}
}

func SetVersion(v string) {
	version = v
}

func Execute() error {
	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)
	return rootCmd.Execute()
}

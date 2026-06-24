package commands

import "github.com/spf13/cobra"

func busCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bus",
		Short: "Bus operations",
	}
	cmd.AddCommand(busSearchCommand())
	return cmd
}

func busSearchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search bus routes",
		RunE: func(cmd *cobra.Command, args []string) error {
			from, _ := cmd.Flags().GetString("from")
			to, _ := cmd.Flags().GetString("to")
			date, _ := cmd.Flags().GetString("date")
			return postAPI(cmd.Context(), "/open/v1/bus/search", map[string]any{
				"from_code":   from,
				"to_code":     to,
				"depart_date": date,
			})
		},
	}
	cmd.Flags().String("from", "", "departure station or city code")
	cmd.Flags().String("to", "", "arrival station or city code")
	cmd.Flags().String("date", "", "departure date, YYYY-MM-DD")
	_ = cmd.MarkFlagRequired("from")
	_ = cmd.MarkFlagRequired("to")
	_ = cmd.MarkFlagRequired("date")
	return cmd
}

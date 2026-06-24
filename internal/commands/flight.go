package commands

import (
	"github.com/spf13/cobra"
)

func flightCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "flight",
		Short: "Flight operations",
	}
	cmd.AddCommand(flightSearchCommand())
	return cmd
}

func flightSearchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search flights",
		RunE: func(cmd *cobra.Command, args []string) error {
			from, _ := cmd.Flags().GetString("from")
			to, _ := cmd.Flags().GetString("to")
			date, _ := cmd.Flags().GetString("date")
			cabinClass, _ := cmd.Flags().GetString("cabin-class")
			adult, _ := cmd.Flags().GetInt("adult")
			child, _ := cmd.Flags().GetInt("child")
			infant, _ := cmd.Flags().GetInt("infant")

			return postAPI(cmd.Context(), "/open/v1/flight/search", map[string]any{
				"from_code":   from,
				"to_code":     to,
				"depart_date": date,
				"cabin_class": cabinClass,
				"passengers": map[string]int{
					"adult":  adult,
					"child":  child,
					"infant": infant,
				},
			})
		},
	}
	cmd.Flags().String("from", "", "departure city or airport code")
	cmd.Flags().String("to", "", "arrival city or airport code")
	cmd.Flags().String("date", "", "departure date, YYYY-MM-DD")
	cmd.Flags().String("cabin-class", "economy", "cabin class")
	cmd.Flags().Int("adult", 1, "adult passenger count")
	cmd.Flags().Int("child", 0, "child passenger count")
	cmd.Flags().Int("infant", 0, "infant passenger count")
	_ = cmd.MarkFlagRequired("from")
	_ = cmd.MarkFlagRequired("to")
	_ = cmd.MarkFlagRequired("date")
	return cmd
}

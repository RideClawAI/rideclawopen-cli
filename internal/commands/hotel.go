package commands

import "github.com/spf13/cobra"

func hotelCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hotel",
		Short: "Hotel operations",
	}
	cmd.AddCommand(hotelSearchCommand())
	return cmd
}

func hotelSearchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search hotels",
		RunE: func(cmd *cobra.Command, args []string) error {
			city, _ := cmd.Flags().GetString("city")
			checkin, _ := cmd.Flags().GetString("checkin")
			checkout, _ := cmd.Flags().GetString("checkout")
			keyword, _ := cmd.Flags().GetString("keyword")
			return postAPI(cmd.Context(), "/open/v1/hotel/search", map[string]any{
				"city":      city,
				"check_in":  checkin,
				"check_out": checkout,
				"keyword":   keyword,
			})
		},
	}
	cmd.Flags().String("city", "", "city name or city code")
	cmd.Flags().String("checkin", "", "check-in date, YYYY-MM-DD")
	cmd.Flags().String("checkout", "", "check-out date, YYYY-MM-DD")
	cmd.Flags().String("keyword", "", "hotel keyword")
	_ = cmd.MarkFlagRequired("city")
	_ = cmd.MarkFlagRequired("checkin")
	_ = cmd.MarkFlagRequired("checkout")
	return cmd
}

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
			tripMode, _ := cmd.Flags().GetString("trip-mode")
			tripType, _ := cmd.Flags().GetString("trip-type")
			from, _ := cmd.Flags().GetString("from")
			to, _ := cmd.Flags().GetString("to")
			fromAirport, _ := cmd.Flags().GetString("from-airport")
			toAirport, _ := cmd.Flags().GetString("to-airport")
			date, _ := cmd.Flags().GetString("date")
			returnDate, _ := cmd.Flags().GetString("return-date")
			cabinClass, _ := cmd.Flags().GetString("cabin-class")
			airline, _ := cmd.Flags().GetString("airline")
			flightNo, _ := cmd.Flags().GetString("flight-no")
			departTimeFrom, _ := cmd.Flags().GetString("depart-time-from")
			departTimeTo, _ := cmd.Flags().GetString("depart-time-to")
			page, _ := cmd.Flags().GetInt("page")
			pageSize, _ := cmd.Flags().GetInt("page-size")
			sortBy, _ := cmd.Flags().GetString("sort-by")
			tag, _ := cmd.Flags().GetString("tag")
			adult, _ := cmd.Flags().GetInt("adult")
			child, _ := cmd.Flags().GetInt("child")
			infant, _ := cmd.Flags().GetInt("infant")

			return postAPI(cmd.Context(), "/open/v1/flight/search", map[string]any{
				"trip_mode":         tripMode,
				"trip_type":         tripType,
				"from_code":         from,
				"to_code":           to,
				"from_airport_code": fromAirport,
				"to_airport_code":   toAirport,
				"depart_date":       date,
				"return_date":       returnDate,
				"cabin_class":       cabinClass,
				"airline_code":      airline,
				"flight_no":         flightNo,
				"depart_time_from":  departTimeFrom,
				"depart_time_to":    departTimeTo,
				"page":              page,
				"page_size":         pageSize,
				"sort_by":           sortBy,
				"tag":               tag,
				"passengers": map[string]int{
					"adult":  adult,
					"child":  child,
					"infant": infant,
				},
			})
		},
	}
	cmd.Flags().String("trip-mode", "domestic", "trip mode: domestic|international")
	cmd.Flags().String("trip-type", "oneway", "trip type: oneway|roundtrip")
	cmd.Flags().String("from", "", "departure city or airport code")
	cmd.Flags().String("to", "", "arrival city or airport code")
	cmd.Flags().String("from-airport", "", "departure airport code")
	cmd.Flags().String("to-airport", "", "arrival airport code")
	cmd.Flags().String("date", "", "departure date, YYYY-MM-DD")
	cmd.Flags().String("return-date", "", "return date for round trips, YYYY-MM-DD")
	cmd.Flags().String("cabin-class", "economy", "cabin class")
	cmd.Flags().String("airline", "", "airline code")
	cmd.Flags().String("flight-no", "", "flight number")
	cmd.Flags().String("depart-time-from", "", "earliest departure time, HH:mm")
	cmd.Flags().String("depart-time-to", "", "latest departure time, HH:mm")
	cmd.Flags().Int("page", 1, "page number")
	cmd.Flags().Int("page-size", 20, "page size")
	cmd.Flags().String("sort-by", "price", "sort by: price|time|duration")
	cmd.Flags().String("tag", "", "round-trip return matching tag")
	cmd.Flags().Int("adult", 1, "adult passenger count")
	cmd.Flags().Int("child", 0, "child passenger count")
	cmd.Flags().Int("infant", 0, "infant passenger count")
	_ = cmd.MarkFlagRequired("from")
	_ = cmd.MarkFlagRequired("to")
	_ = cmd.MarkFlagRequired("date")
	return cmd
}

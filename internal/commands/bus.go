package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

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
			startCityCode, _ := cmd.Flags().GetString("start-city-code")
			endCityCode, _ := cmd.Flags().GetString("end-city-code")
			startAddr, _ := cmd.Flags().GetString("start-addr")
			startLng, _ := cmd.Flags().GetFloat64("start-lng")
			startLat, _ := cmd.Flags().GetFloat64("start-lat")
			endAddr, _ := cmd.Flags().GetString("end-addr")
			endLng, _ := cmd.Flags().GetFloat64("end-lng")
			endLat, _ := cmd.Flags().GetFloat64("end-lat")
			distType, _ := cmd.Flags().GetInt("dist-type")
			sortBy, _ := cmd.Flags().GetString("sort-by")
			page, _ := cmd.Flags().GetInt("page")
			pageSize, _ := cmd.Flags().GetInt("page-size")
			if startCityCode == "" {
				startCityCode = from
			}
			if endCityCode == "" {
				endCityCode = to
			}
			if startCityCode == "" {
				return fmt.Errorf("start city code is required: use --from or --start-city-code")
			}
			if endCityCode == "" {
				return fmt.Errorf("end city code is required: use --to or --end-city-code")
			}
			return postAPI(cmd.Context(), "/open/v1/bus/search", map[string]any{
				"start_city_code": startCityCode,
				"end_city_code":   endCityCode,
				"date":            date,
				"start_addr":      startAddr,
				"start_lng":       startLng,
				"start_lat":       startLat,
				"end_addr":        endAddr,
				"end_lng":         endLng,
				"end_lat":         endLat,
				"dist_type":       distType,
				"sort_by":         sortBy,
				"page":            page,
				"page_size":       pageSize,
			})
		},
	}
	cmd.Flags().String("from", "", "departure station or city code")
	cmd.Flags().String("to", "", "arrival station or city code")
	cmd.Flags().String("start-city-code", "", "departure city code")
	cmd.Flags().String("end-city-code", "", "arrival city code")
	cmd.Flags().String("date", "", "departure date, YYYY-MM-DD")
	cmd.Flags().String("start-addr", "", "departure address")
	cmd.Flags().Float64("start-lng", 0, "departure longitude")
	cmd.Flags().Float64("start-lat", 0, "departure latitude")
	cmd.Flags().String("end-addr", "", "arrival address")
	cmd.Flags().Float64("end-lng", 0, "arrival longitude")
	cmd.Flags().Float64("end-lat", 0, "arrival latitude")
	cmd.Flags().Int("dist-type", 0, "distance filter: 1=0-3km, 2=3-10km")
	cmd.Flags().String("sort-by", "", "sort by: dep_time|price|distance")
	cmd.Flags().Int("page", 1, "page number")
	cmd.Flags().Int("page-size", 20, "page size")
	_ = cmd.MarkFlagRequired("date")
	return cmd
}

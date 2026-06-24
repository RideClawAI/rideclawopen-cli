package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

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
			destination, _ := cmd.Flags().GetString("destination")
			checkin, _ := cmd.Flags().GetString("checkin")
			checkout, _ := cmd.Flags().GetString("checkout")
			adcode, _ := cmd.Flags().GetString("adcode")
			longitude, _ := cmd.Flags().GetFloat64("longitude")
			latitude, _ := cmd.Flags().GetFloat64("latitude")
			roomCount, _ := cmd.Flags().GetInt("room-count")
			adultCount, _ := cmd.Flags().GetInt("adult-count")
			keyword, _ := cmd.Flags().GetString("keyword")
			scene, _ := cmd.Flags().GetString("scene")
			sortBy, _ := cmd.Flags().GetString("sort-by")
			page, _ := cmd.Flags().GetInt("page")
			pageSize, _ := cmd.Flags().GetInt("page-size")

			if destination == "" {
				destination = keyword
			}
			if adcode == "" {
				adcode = city
			}
			if destination == "" {
				return fmt.Errorf("destination is required: use --destination")
			}

			body := map[string]any{
				"destination": destination,
				"check_in":    checkin,
				"check_out":   checkout,
				"adcode":      adcode,
				"longitude":   longitude,
				"latitude":    latitude,
				"room_count":  roomCount,
				"adult_count": adultCount,
				"scene":       scene,
				"sort_by":     sortBy,
				"page":        page,
				"page_size":   pageSize,
			}
			if filters := hotelSearchFilters(cmd); len(filters) > 0 {
				body["filters"] = filters
			}
			return postAPI(cmd.Context(), "/open/v1/hotel/search", body)
		},
	}
	cmd.Flags().String("city", "", "city name or city code")
	cmd.Flags().String("destination", "", "destination text: city, district, business zone, or hotel name")
	cmd.Flags().String("checkin", "", "check-in date, YYYY-MM-DD")
	cmd.Flags().String("checkout", "", "check-out date, YYYY-MM-DD")
	cmd.Flags().String("adcode", "", "administrative district code or city name")
	cmd.Flags().Float64("longitude", 0, "longitude for distance sorting")
	cmd.Flags().Float64("latitude", 0, "latitude for distance sorting")
	cmd.Flags().Int("room-count", 1, "room count")
	cmd.Flags().Int("adult-count", 2, "adult guest count")
	cmd.Flags().String("keyword", "", "deprecated alias for --destination")
	cmd.Flags().String("scene", "", "scene: couple|family|senior|business|inbound")
	cmd.Flags().String("sort-by", "best", "sort by: best|price|rating|star|distance")
	cmd.Flags().Int("page", 1, "page number")
	cmd.Flags().Int("page-size", 10, "page size")
	cmd.Flags().Float64("min-price", 0, "minimum price in CNY")
	cmd.Flags().Float64("max-price", 0, "maximum price in CNY")
	cmd.Flags().IntSlice("star-levels", nil, "star levels, for example 4,5")
	cmd.Flags().Float64("min-review-score", 0, "minimum review score")
	cmd.Flags().String("hotel-brand", "", "hotel brand")
	cmd.Flags().Float64("max-distance-km", 0, "maximum distance in kilometers")
	cmd.Flags().Bool("has-wifi", false, "filter hotels with WiFi")
	cmd.Flags().Bool("has-parking", false, "filter hotels with parking")
	cmd.Flags().Bool("has-swimming-pool", false, "filter hotels with swimming pool")
	cmd.Flags().Bool("has-gymnasium", false, "filter hotels with gymnasium")
	cmd.Flags().Bool("has-restaurant", false, "filter hotels with restaurant")
	cmd.Flags().Bool("has-child-facility", false, "filter hotels with child facilities")
	_ = cmd.MarkFlagRequired("checkin")
	_ = cmd.MarkFlagRequired("checkout")
	return cmd
}

func hotelSearchFilters(cmd *cobra.Command) map[string]any {
	filters := make(map[string]any)
	addChangedFloat64(cmd, filters, "min-price", "min_price")
	addChangedFloat64(cmd, filters, "max-price", "max_price")
	if cmd.Flags().Changed("star-levels") {
		value, _ := cmd.Flags().GetIntSlice("star-levels")
		filters["star_levels"] = value
	}
	addChangedFloat64(cmd, filters, "min-review-score", "min_review_score")
	addChangedString(cmd, filters, "hotel-brand", "hotel_brand")
	addChangedFloat64(cmd, filters, "max-distance-km", "max_distance_km")
	addChangedBoolPtr(cmd, filters, "has-wifi", "has_wifi")
	addChangedBoolPtr(cmd, filters, "has-parking", "has_parking")
	addChangedBoolPtr(cmd, filters, "has-swimming-pool", "has_swimming_pool")
	addChangedBoolPtr(cmd, filters, "has-gymnasium", "has_gymnasium")
	addChangedBoolPtr(cmd, filters, "has-restaurant", "has_restaurant")
	addChangedBoolPtr(cmd, filters, "has-child-facility", "has_child_facility")
	return filters
}

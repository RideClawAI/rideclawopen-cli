package commands

import (
	"net/url"

	"github.com/spf13/cobra"
)

func orderCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "order",
		Short: "Order operations",
	}
	cmd.AddCommand(orderGetCommand())
	cmd.AddCommand(orderCancelCommand())
	return cmd
}

func orderGetCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get order details",
		RunE: func(cmd *cobra.Command, args []string) error {
			orderID, _ := cmd.Flags().GetString("id")
			return getAPI(cmd.Context(), "/open/v1/order/get?id="+url.QueryEscape(orderID))
		},
	}
	cmd.Flags().String("id", "", "order ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func orderCancelCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cancel",
		Short: "Cancel an order",
		RunE: func(cmd *cobra.Command, args []string) error {
			orderID, _ := cmd.Flags().GetString("id")
			reason, _ := cmd.Flags().GetString("reason")
			return postAPI(cmd.Context(), "/open/v1/order/cancel", map[string]any{
				"order_id": orderID,
				"reason":   reason,
			})
		},
	}
	cmd.Flags().String("id", "", "order ID")
	cmd.Flags().String("reason", "", "cancellation reason")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

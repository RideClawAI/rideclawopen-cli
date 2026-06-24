package commands

import (
	"fmt"

	"github.com/rideclaw/rideclaw-cli/internal/client"
	"github.com/spf13/cobra"
)

func loginCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Save an API access token",
		Long: `Save a RideClaw Open API access token to ~/.rideclaw/config.yaml.

Create an access token in the Open Platform console:
https://open.longxiachuxing.com/console`,
		RunE: func(cmd *cobra.Command, args []string) error {
			token, _ := cmd.Flags().GetString("token")
			baseURL, _ := cmd.Flags().GetString("base-url")
			profile, _ := cmd.Flags().GetString("profile")
			if token == "" {
				return fmt.Errorf("token is required: rideclaw login --token rdak_live_xxxxx")
			}

			if err := client.SaveConfig(&client.Config{
				BaseURL: baseURL,
				Token:   token,
				Profile: profile,
			}); err != nil {
				return fmt.Errorf("save config: %w", err)
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Token saved to ~/.rideclaw/config.yaml")
			fmt.Fprintf(cmd.OutOrStdout(), "Profile: %s\n", profile)
			fmt.Fprintf(cmd.OutOrStdout(), "API: %s\n", baseURL)
			return nil
		},
	}
	cmd.Flags().String("token", "", "access token (rdak_live_* or rdak_test_*)")
	cmd.Flags().String("base-url", "https://api.longxiachuxing.com", "API base URL")
	cmd.Flags().String("profile", "sandbox", "profile name: sandbox|production")
	_ = cmd.MarkFlagRequired("token")
	return cmd
}

package commands

import "github.com/spf13/cobra"

func addChangedString(cmd *cobra.Command, target map[string]any, flagName, jsonName string) {
	if !cmd.Flags().Changed(flagName) {
		return
	}
	value, _ := cmd.Flags().GetString(flagName)
	target[jsonName] = value
}

func addChangedFloat64(cmd *cobra.Command, target map[string]any, flagName, jsonName string) {
	if !cmd.Flags().Changed(flagName) {
		return
	}
	value, _ := cmd.Flags().GetFloat64(flagName)
	target[jsonName] = value
}

func addChangedBoolPtr(cmd *cobra.Command, target map[string]any, flagName, jsonName string) {
	if !cmd.Flags().Changed(flagName) {
		return
	}
	value, _ := cmd.Flags().GetBool(flagName)
	target[jsonName] = value
}

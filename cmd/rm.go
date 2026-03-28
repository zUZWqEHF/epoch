package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/zUZWqEHF/epoch/registry"
)

func newRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <name>:<tag>",
		Short: "Remove a snapshot tag from the registry",
		Long: `Removes the manifest for the given name:tag.
Blobs are NOT deleted (they may be shared by other tags).
Use epoch gc (future) to clean up unreferenced blobs.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, tag := parseRef(args[0])
			ctx := cmd.Context()

			reg, err := registry.NewFromEnv()
			if err != nil {
				return err
			}

			if err := reg.DeleteManifest(ctx, name, tag); err != nil {
				return err
			}
			fmt.Printf("Removed %s:%s\n", name, tag)
			return nil
		},
	}
}

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/zUZWqEHF/epoch/cocoon"
	"github.com/zUZWqEHF/epoch/registry"
)

func newPushCmd() *cobra.Command {
	var tag string

	cmd := &cobra.Command{
		Use:   "push <snapshot-name>",
		Short: "Push a Cocoon snapshot to Epoch registry",
		Long: `Upload a local Cocoon snapshot to TOS as a content-addressable artifact.

Each file in the snapshot data directory is hashed and uploaded as a blob.
A manifest is created referencing all blobs with their digests.
Existing blobs are skipped (dedup by SHA-256).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			ctx := cmd.Context()

			reg, err := registry.NewFromEnv()
			if err != nil {
				return err
			}
			paths := cocoon.NewPaths(flagRootDir)

			progress := func(msg string) {
				fmt.Println(msg)
			}

			m, err := reg.Push(ctx, paths, name, tag, progress)
			if err != nil {
				return err
			}

			fmt.Printf("\n=== Pushed %s:%s ===\n", m.Name, m.Tag)
			fmt.Printf("  snapshot-id: %s\n", m.SnapshotID)
			fmt.Printf("  layers:      %d\n", len(m.Layers))
			fmt.Printf("  base-images: %d\n", len(m.BaseImages))
			fmt.Printf("  total-size:  %s\n", cocoon.HumanSize(m.TotalSize))
			return nil
		},
	}

	cmd.Flags().StringVarP(&tag, "tag", "t", "latest", "Tag for this snapshot")
	return cmd
}

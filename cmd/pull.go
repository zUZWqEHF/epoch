package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zUZWqEHF/epoch/cocoon"
	"github.com/zUZWqEHF/epoch/registry"
)

func newPullCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "pull <name>[:<tag>]",
		Short: "Pull a snapshot from Epoch registry to local Cocoon storage",
		Long: `Download a snapshot manifest and all referenced blobs from TOS.
Writes files to the Cocoon snapshot data directory and updates snapshots.json.

Existing files are skipped (resume-safe).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, tag := parseRef(args[0])
			ctx := cmd.Context()

			reg, err := registry.NewFromEnv()
			if err != nil {
				return err
			}
			paths := cocoon.NewPaths(flagRootDir)

			progress := func(msg string) {
				fmt.Println(msg)
			}

			m, err := reg.Pull(ctx, paths, name, tag, progress)
			if err != nil {
				return err
			}

			fmt.Printf("\n=== Pulled %s:%s ===\n", m.Name, m.Tag)
			fmt.Printf("  snapshot-id: %s\n", m.SnapshotID)
			fmt.Printf("  layers:      %d\n", len(m.Layers))
			fmt.Printf("  total-size:  %s\n", cocoon.HumanSize(m.TotalSize))
			fmt.Println("Verify: cocoon snapshot list")
			return nil
		},
	}
}

func parseRef(ref string) (string, string) {
	if i := strings.LastIndex(ref, ":"); i > 0 {
		return ref[:i], ref[i+1:]
	}
	return ref, "latest"
}

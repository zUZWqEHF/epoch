package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/zUZWqEHF/epoch/registry"
)

func newTagCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tag <name>:<existing-tag> <name>:<new-tag>",
		Short: "Create a new tag for an existing snapshot",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			srcName, srcTag := parseRef(args[0])
			dstName, dstTag := parseRef(args[1])
			ctx := cmd.Context()

			if dstName != srcName {
				return fmt.Errorf("cross-repository tagging not supported: %s vs %s", srcName, dstName)
			}

			reg, err := registry.NewFromEnv()
			if err != nil {
				return err
			}

			// Pull existing manifest.
			m, err := reg.PullManifest(ctx, srcName, srcTag)
			if err != nil {
				return fmt.Errorf("source %s:%s: %w", srcName, srcTag, err)
			}

			// Re-push with new tag.
			m.Tag = dstTag
			if err := reg.PushManifest(ctx, m); err != nil {
				return fmt.Errorf("push %s:%s: %w", dstName, dstTag, err)
			}

			fmt.Printf("Tagged %s:%s → %s:%s\n", srcName, srcTag, dstName, dstTag)
			return nil
		},
	}
}

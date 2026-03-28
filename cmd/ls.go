package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zUZWqEHF/epoch/registry"
)

func newLsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "ls [name]",
		Aliases: []string{"list"},
		Short:   "List snapshots in the Epoch registry",
		Long:    `Without arguments, lists all repositories. With a name, lists all tags for that repository.`,
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			reg, err := registry.NewFromEnv()
			if err != nil {
				return err
			}

			if len(args) == 1 {
				// List tags for a specific repo.
				name := args[0]
				tags, err := reg.ListTags(ctx, name)
				if err != nil {
					return err
				}
				if len(tags) == 0 {
					fmt.Printf("No tags found for %s\n", name)
					return nil
				}
				sort.Strings(tags)
				fmt.Printf("Tags for %s:\n", name)
				for _, t := range tags {
					fmt.Printf("  %s:%s\n", name, t)
				}
				return nil
			}

			// List all repositories from catalog.
			cat, err := reg.GetCatalog(ctx)
			if err != nil {
				return err
			}

			if len(cat.Repositories) == 0 {
				fmt.Println("No snapshots in registry")
				return nil
			}

			// Sort by name.
			names := make([]string, 0, len(cat.Repositories))
			for n := range cat.Repositories {
				names = append(names, n)
			}
			sort.Strings(names)

			fmt.Printf("%-30s  %-20s  %s\n", "REPOSITORY", "TAGS", "UPDATED")
			fmt.Println(strings.Repeat("-", 70))
			for _, n := range names {
				repo := cat.Repositories[n]
				tags := make([]string, 0, len(repo.Tags))
				for t := range repo.Tags {
					tags = append(tags, t)
				}
				sort.Strings(tags)
				fmt.Printf("%-30s  %-20s  %s\n", n, strings.Join(tags, ", "), repo.UpdatedAt.Format("2006-01-02 15:04"))
			}
			return nil
		},
	}
}

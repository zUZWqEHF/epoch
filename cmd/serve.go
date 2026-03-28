package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/zUZWqEHF/epoch/registry"
	"github.com/zUZWqEHF/epoch/server"
	"github.com/zUZWqEHF/epoch/store"
)

func newServeCmd() *cobra.Command {
	var (
		addr string
		dsn  string
	)
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the Epoch HTTP server (registry V2 + control plane)",
		Long: `Start the Epoch HTTP server that provides:
  - /v2/ — OCI Distribution-shaped pull API (manifests + blob streaming)
  - /api/ — Control plane API backed by MySQL
  - /    — Web UI for browsing repositories and tags

Requires a MySQL database. Start one with:
  cd deploy && docker compose up -d`,
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := registry.NewFromEnv()
			if err != nil {
				return fmt.Errorf("init registry: %w", err)
			}

			db, err := store.New(dsn)
			if err != nil {
				return fmt.Errorf("init mysql: %w", err)
			}
			defer db.Close()

			srv := server.New(reg, db, addr)
			return srv.ListenAndServe()
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "0.0.0.0:80", "Listen address (host:port)")
	cmd.Flags().StringVar(&dsn, "dsn", "epoch:epoch@tcp(127.0.0.1:3306)/epoch?parseTime=true", "MySQL DSN")
	return cmd
}

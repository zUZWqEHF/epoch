package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	flagRootDir   string
	flagNamespace string
	flagConfigMap string
)

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "epoch",
		Short: "Epoch — Cocoon VM snapshot registry backed by S3",
		Long: `Epoch is a Harbor-like registry for Cocoon MicroVM snapshots.

Snapshots are stored as content-addressable blobs on S3-compatible
storage with SHA-256 deduplication, manifest versioning, and tag management.

S3 credentials are read from:
  1. Environment variables: S3_ACCESS_KEY, S3_SECRET_KEY, S3_BUCKET, S3_ENDPOINT, S3_REGION
  2. ~/.ofs/s3.env
  3. Kubernetes ConfigMap (--namespace, --configmap flags)`,
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&flagRootDir, "root-dir", "/data01/cocoon", "Cocoon root directory")
	root.PersistentFlags().StringVar(&flagNamespace, "namespace", "prod", "Kubernetes namespace for ConfigMap")
	root.PersistentFlags().StringVar(&flagConfigMap, "configmap", "agent-env", "ConfigMap name with TOS credentials")

	root.AddCommand(
		newPushCmd(),
		newPullCmd(),
		newLsCmd(),
		newTagCmd(),
		newRmCmd(),
		newInspectCmd(),
		newServeCmd(),
	)
	return root
}

func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

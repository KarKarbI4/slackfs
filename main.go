package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/spf13/cobra"
)

var debug bool

var rootCmd = &cobra.Command{
	Use:   "slack-fuse <mountpoint>",
	Short: "Slack API exposed as a filesystem",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		mountpoint := args[0]

		auth, err := loadAuth()
		if err != nil {
			return err
		}

		client := NewSlackClient(auth)

		server, err := fs.Mount(mountpoint, &Root{client: client}, &fs.Options{
			MountOptions: fuse.MountOptions{
				FsName: "slack-fuse",
				Name:   "slack-fuse",
				Debug:  debug,
			},
		})
		if err != nil {
			return fmt.Errorf("mount failed: %w", err)
		}

		fmt.Printf("Mounted at %s\n", mountpoint)

		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

		for sig := range sigCh {
			fmt.Println("Shutting down...")
			if err := server.Unmount(); err != nil {
				if sig == syscall.SIGTERM {
					return fmt.Errorf("unmount failed: %w", err)
				}
				log.Printf("Unmount failed: %v (still running, send SIGTERM to force)", err)
				continue
			}
			server.Wait()
			return nil
		}
		return nil
	},
}

func init() {
	rootCmd.Flags().BoolVar(&debug, "debug", false, "enable FUSE debug logging")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

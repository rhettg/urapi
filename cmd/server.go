package cmd

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rhettg/urapi/internal/server"
	"github.com/spf13/cobra"
)

var (
	addr        string
	storagePath string
	sessionPath string
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the API server",
	Long:  `Start the Universal Resource API server to accept and serve resources.`,
	RunE:  runServer,
}

func init() {
	serverCmd.Flags().StringVarP(&addr, "addr", "a", ":8080", "Address to listen on")
	serverCmd.Flags().StringVarP(&storagePath, "storage", "s", "./data", "Path to store resources")
	serverCmd.Flags().StringVar(&sessionPath, "session-path", "", "Path to store agent session recordings (optional)")
	rootCmd.AddCommand(serverCmd)
}

func runServer(cmd *cobra.Command, args []string) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	srv, err := server.New(server.Config{
		Addr:        addr,
		StoragePath: storagePath,
		SessionPath: sessionPath,
		Logger:      logger,
	})
	if err != nil {
		return err
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-quit:
		logger.Info("shutting down server")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	}
}

package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

var port string
var dbPath string
var dataByte []byte

var rootCmd = &cobra.Command{
	Use:   "mock-backend",
	Short: "Start a simple JSON mock backend server",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		if _, err = os.Stat(dbPath); os.IsNotExist(err) {
			return fmt.Errorf("db file does not exist at path: %s", dbPath)
		}
		dataByte, err = os.ReadFile(dbPath)
		if err != nil {
			return fmt.Errorf("failed to read db file: %w", err)
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {

		mux := http.NewServeMux()
		mux.Handle("/favicon.ico", http.NotFoundHandler())
		mux.HandleFunc("/apiv1/systems", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			w.Write(dataByte)
		})

		server := &http.Server{
			Addr:        ":" + port,
			Handler:     mux,
			ReadTimeout: 5 * time.Second,
			IdleTimeout: 30 * time.Second,
		}

		fmt.Println("Mock Server Start on :" + port)

		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()

		go func() {
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				fmt.Printf("Server error: %v\n", err)
			}
		}()

		<-ctx.Done()
		fmt.Println("Shutting down gracefully...")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown error: %w", err)
		}
		return nil
	},
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&port, "port", "p", "8080", "port to listen")
	rootCmd.Flags().StringVarP(&dbPath, "db-path", "d", "./db.json", "path to db.json")
}

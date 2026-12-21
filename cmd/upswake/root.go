package main

import (
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"

	"github.com/TheDarthMole/upswake/internal/network"
)

const (
	rootShortDesc = "UPSWake sends Wake on LAN packets based on a UPS's status"
	rootLongDesc  = `UPSWake sends Wake on LAN packets to target servers

It uses the status of a UPS to determine which servers to wake
using a set of Rego rules defined and the servers in the config file`
)

var (
	Version  string
	LogLevel slog.LevelVar
)

func NewRootCommand() *cobra.Command {
	// represents the base command when called without any subcommands
	return &cobra.Command{
		Use:     "upswake",
		Short:   rootShortDesc,
		Long:    rootLongDesc,
		Version: Version,
	}
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute(ctx context.Context, fs, regoFs afero.Fs, logDestination io.Writer, args []string) int {
	handler := slog.NewJSONHandler(logDestination, &slog.HandlerOptions{
		Level: LogLevel.Level(),
	})
	logger := slog.New(handler)

	bc, err := network.GetAllBroadcastAddresses()
	if err != nil {
		logger.Error(
			"error getting broadcast addresses",
			slog.String("cmd", "root"),
			slog.Any("error", err),
		)
		return 1
	}
	rootCmd := NewRootCommand()
	rootCmd.SetArgs(args[1:])
	rootCmd.SetOut(logDestination)
	rootCmd.SetErr(logDestination)

	wakeCmd := NewWakeCmd(logger, bc)
	rootCmd.AddCommand(wakeCmd)

	jsonCmd := NewJSONCommand(logger)
	rootCmd.AddCommand(jsonCmd)

	serveCmd := NewServeCommand(ctx, logger, fs, regoFs)
	rootCmd.AddCommand(serveCmd)

	healthCheckCmd := NewHealthCheckCommand(logger)
	serveCmd.AddCommand(healthCheckCmd)

	err = rootCmd.ExecuteContext(ctx)
	if err != nil {
		logger.Error(
			"Error executing root command",
			slog.String("cmd", "root"),
			slog.Any("error", err),
		)

		return 1
	}
	return 0
}

func main() {
	fs := afero.NewOsFs()
	regoFs := afero.NewBasePathFs(fs, "rules")
	os.Exit(Execute(context.Background(), fs, regoFs, os.Stdout, os.Args))
}

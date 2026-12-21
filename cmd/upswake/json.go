package main

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"

	"github.com/TheDarthMole/upswake/internal/domain/entity"
	directups "github.com/TheDarthMole/upswake/internal/infrastructure/ups/direct"
)

const (
	jsonShortDesc = "Retrieve JSON from a NUT server"
	jsonLongDesc  = `Retrieve JSON from a NUT server and print it to stdout

This is useful for testing the connection to a NUT server
and for creating rego rules for waking a target`
	jsonExampleDesc = `  upswake json --host 192.168.1.66 --port 3493
  upswake json -H ups.example.com -P 3493 -u myuser -p mypass`
)

type jsonCMD struct {
	logger *slog.Logger
}

func NewJSONCommand(logger *slog.Logger) *cobra.Command {
	childLogger := logger.With(
		slog.String("cmd", "json"),
	)

	jc := &jsonCMD{
		logger: childLogger,
	}

	cmd := &cobra.Command{
		Use:     "json",
		Short:   jsonShortDesc,
		Long:    jsonLongDesc,
		Example: jsonExampleDesc,
		RunE:    jc.JSONRunE,
	}
	setupJSONFlags(cmd)
	return cmd
}

func (j *jsonCMD) JSONRunE(cmd *cobra.Command, _ []string) error {
	port, err := cmd.Flags().GetInt("port")
	if err != nil {
		j.logger.Error("could not get port", slog.Any("error", err))
		return err
	}
	nutServer := &entity.NutServer{
		Name:     "test",
		Host:     cmd.Flag("host").Value.String(),
		Port:     port,
		Username: cmd.Flag("username").Value.String(),
		Password: cmd.Flag("password").Value.String(),
	}

	upsRepo := directups.NewDirectRepository()

	upsData, err := upsRepo.GetJSON(nutServer)
	if err != nil {
		j.logger.Error("failed to get JSON", slog.Any("error", err))
		return err
	}
	fmt.Println(upsData)
	return nil
}

func setupJSONFlags(cmd *cobra.Command) {
	cmd.Flags().StringP("username", "u", "anonymous", "Username for the NUT server")
	cmd.Flags().StringP("password", "p", "anonymous", "Password for the NUT server")
	cmd.Flags().StringP("host", "H", "", "Host address of the NUT server")
	cmd.Flags().IntP("port", "P", entity.DefaultNUTServerPort, "Port number of the NUT server")
	_ = cmd.MarkFlagRequired("host")
}

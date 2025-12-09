package cmd

import (
	"user-details/infrustructure/config"
	"user-details/infrustructure/postgres"
	"user-details/infrustructure/server"
	"user-details/interfaces"
	"user-details/usecase"

	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
    Use:   "serve",
    Short: "Start the API server",
    RunE: func(cmd *cobra.Command, args []string) error {
    	// load config
		cfg := config.LoadConfig()

		// connect to db
		pg, err := postgres.Connect(cfg.PostgresDB)

		if err != nil {
			return err
		}

		// create repo -> service -> handler
		userRepo := postgres.NewUserRepository(pg)
		userService := usecase.NewUserService(userRepo)
		userHandler := interfaces.NewUserHandler(userService)

		return server.Start(cfg.ServerPort.ServerPort, userHandler)
	},
}

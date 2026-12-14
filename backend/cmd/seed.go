package cmd

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/spf13/cobra"

	"control-financiero-backend/config"
	"control-financiero-backend/internal/adapters/secondary/postgres"
	"control-financiero-backend/internal/adapters/secondary/security"
)

var seedAdminCmd = &cobra.Command{
	Use:   "seed-admin",
	Short: "Crea el usuario administrador inicial de forma idempotente",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		name, _ := cmd.Flags().GetString("name")
		email, _ := cmd.Flags().GetString("email")
		password, _ := cmd.Flags().GetString("password")

		name = strings.TrimSpace(name)
		email = strings.ToLower(strings.TrimSpace(email))
		if len(name) < 3 {
			return fmt.Errorf("seed-admin: --name debe tener al menos 3 caracteres")
		}
		if _, err := mail.ParseAddress(email); err != nil {
			return fmt.Errorf("seed-admin: --email inválido")
		}
		if len(password) < 8 || len(password) > 72 {
			return fmt.Errorf("seed-admin: --password debe tener entre 8 y 72 bytes")
		}

		dsn, err := config.DatabaseURL(configFile)
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		db, err := postgres.Open(ctx, dsn, postgres.Options{})
		if err != nil {
			return fmt.Errorf("db: %w", err)
		}
		defer db.Close()

		hasher := security.NewHasher(security.DefaultBcryptCost)
		hash, err := hasher.Hash([]byte(password))
		if err != nil {
			return fmt.Errorf("seed-admin: hashear contraseña: %w", err)
		}

		repo := postgres.NewAuthRepository(db)
		created, err := repo.EnsureAdmin(ctx, name, email, hash)
		if err != nil {
			return err
		}
		if created {
			fmt.Printf("seed-admin: administrador creado (%s)\n", email)
		} else {
			fmt.Printf("seed-admin: el correo %s ya estaba registrado\n", email)
		}
		return nil
	},
}

func init() {
	seedAdminCmd.Flags().String("name", "Administrador", "nombre completo del administrador")
	seedAdminCmd.Flags().String("email", "", "correo del administrador (obligatorio)")
	seedAdminCmd.Flags().String("password", "", "contraseña del administrador (obligatorio, 8..72 bytes)")
	_ = seedAdminCmd.MarkFlagRequired("email")
	_ = seedAdminCmd.MarkFlagRequired("password")
	rootCmd.AddCommand(seedAdminCmd)
}

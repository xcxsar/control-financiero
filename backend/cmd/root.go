// Package cmd implementa la CLI del backend con subcomandos Cobra.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var configFile string

var rootCmd = &cobra.Command{
	Use:           "control-financiero-backend",
	Short:         "Backend de Control Financiero (API REST)",
	Long:          "API REST en Go con Chi para el control financiero de la asociación civil.",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "",
		"archivo .env opcional (las variables de entorno tienen prioridad)")
}

// Execute ejecuta el comando raíz.
func Execute() error {
	return rootCmd.Execute()
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

// control-financiero-backend es el binario de la API REST de Control Financiero.
// Ver cmd/ para los subcomandos (server, seed-admin).
package main

import (
	"fmt"
	"os"
	_ "time/tzdata"

	"control-financiero-backend/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

package cmd

import (
	"fmt"
	"net"
	"strings"
	"github.com/spf13/cobra"
)

var Host string

var validarCmd = &cobra.Command{
	Use:   "validate",
	Short: "Usado para validar ip",
	Long:  `A validação é feito pelo net e os flags pelo o cobra cli.`,
	Run: func(cmd *cobra.Command, args []string) {
		host := strings.TrimSpace(Host)
		ipvalido := net.ParseIP(host) != nil
		_, erro := net.LookupHost(host)
		hostvalido := erro == nil
		if hostvalido || ipvalido {
			fmt.Println("\nHost Valido")
		} else {
			fmt.Println("\nHost Invalido")
		}
	},
}

func init() {
	rootCmd.AddCommand(validarCmd)

	validarCmd.Flags().StringVarP(&Host, "host", "H", "localhost", "Alvo para validar")
}

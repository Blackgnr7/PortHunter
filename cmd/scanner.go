package cmd

import (
	"fmt"
	"net"
	"time"

	"github.com/spf13/cobra"
)

var scannerhost string
var start int
var end int

var scannerCmd = &cobra.Command{
	Use:   "scanner",
	Short: "scannear host ou ip com portas de forma rapida",
	Long: `scannear host ou ip com portas de forma rapida com 
net em cada 100 milisegundos.`,
	Run: func(cmd *cobra.Command, args []string) {
		for port := start; port <= end; port++ {
			address := net.JoinHostPort(scannerhost, fmt.Sprintf("%d", port))
			conn, erro := net.DialTimeout("tcp", address, 100*time.Millisecond)
			if erro == nil {
				fmt.Printf("Porta %d aberta\n", port)
				conn.Close()
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(scannerCmd)

	scannerCmd.Flags().StringVarP(&scannerhost, "host", "H", "localhost", "Alvo para scanear")
	scannerCmd.Flags().IntVarP(&end, "end", "e", 65535, "o valor end de um scanner")
	scannerCmd.Flags().IntVarP(&start, "start", "s", 1, "o valor start de um scanner")
}

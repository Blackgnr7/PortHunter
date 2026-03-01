package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "porthunter",
	Short: "usado pra validar e scanner portas no go",
	Long: `Usado para validar e scanner portas com net e usando cobra cli para os flags e testando imports para aprender`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}



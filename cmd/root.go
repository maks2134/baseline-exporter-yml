package cmd

import (
	"fmt"
	"os"

	"beseller-yml-exporter/internal/service"

	"github.com/spf13/cobra"
)

var (
	outputFile string
	apiToken   string
)

var rootCmd = &cobra.Command{
	Use:   "beseller-yml-exporter",
	Short: "Экспортер категорий и товаров из тестового магазина GraphQL в YML",
	RunE: func(cmd *cobra.Command, args []string) error {
		if apiToken == "" {
			return fmt.Errorf("укажите токен API через флаг --token")
		}

	},
}

func init() {
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "yml_catalog.xml", "Файл для сохранения YML")
	rootCmd.Flags().StringVarP(&apiToken, "token", "t", "", "API токен Beseller")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println("Ошибка:", err)
		os.Exit(1)
	}
}

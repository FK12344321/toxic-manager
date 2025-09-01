package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"toxic-manager/cmd/metrics"
	"toxic-manager/cmd/toxics"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "",
	Short: "CLI to execute toxics",
}

var runToxicCmd = &cobra.Command{
	Use:   "toxic",
	Short: "Runs toxic scenario",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		err := toxics.RunToxicScenario(args[0])

		if err != nil {
			fmt.Println("Could not execute: " + err.Error())
		}
	},
}

var runToxicScenarioContinuouslyCmd = &cobra.Command{
	Use:   "toxic-cont",
	Short: "Runs all the toxic scenarios continuously",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		timeout, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println(err)
			return
		}
		jitter, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			fmt.Println(err)
			return
		}

		err = toxics.RunToxicScenarioContinuously(timeout, float32(jitter))
		if err != nil {
			fmt.Println("Could not execute: " + err.Error())
		}
	},
}

var loadMetricsCmd = &cobra.Command{
	Use:   "load",
	Short: "Loads all the metrics from prometheus",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		prometheusURL := "http://10.90.138.49:9090"
		// start := time.Now().Add(-24 * 1 * time.Hour)
		// end := time.Now()
		// s_t, err := strconv.ParseInt("1735830000", 10, 0)
		// e_t, err := strconv.ParseInt("1735906734", 10, 0)
		// start := time.Unix(s_t, 0)
		// end := time.Unix(e_t, 0)

		metrics, err := metrics.FetchMetrics(prometheusURL, args[0])

		if err != nil {
			fmt.Println(err)
		}

		metricsJson, err := json.MarshalIndent(metrics, "", "  ")
		if err != nil {
			fmt.Println(err)
		}

		fmt.Println(string(metricsJson))
	},
}

func Execute() {
	rootCmd.AddCommand(runToxicCmd)
	rootCmd.AddCommand(loadMetricsCmd)
	rootCmd.AddCommand(runToxicScenarioContinuouslyCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

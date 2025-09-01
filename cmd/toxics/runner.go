package toxics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"time"
	"toxic-manager/cmd/grafana"

	"github.com/apenella/go-ansible/pkg/execute"
	"github.com/apenella/go-ansible/pkg/playbook"
)

func RunToxicScenarioContinuously(timeout int, jitter float32) error {
	config, err := parseConfig()
	if err != nil {
		return err
	}

	for i := range config.Scenarios {
		j := rand.IntN(i + 1)
		config.Scenarios[i], config.Scenarios[j] = config.Scenarios[j], config.Scenarios[i]
	}

	for _, scenario := range config.Scenarios {
		var waitFor time.Duration
		if rand.Float64() > 0.5 {
			waitFor = time.Duration((float32(timeout) * (1.0 + rand.Float32()*jitter))) * time.Second
		} else {
			waitFor = time.Duration((float32(timeout) * (1.0 - rand.Float32()*jitter))) * time.Second
		}
		time.Sleep(waitFor)
		fmt.Printf("Running %s after waiting for %.2f minutes\n", scenario.Name, waitFor.Minutes())
		go RunToxicScenario(scenario.Name)
	}

	return nil
}

func RunToxicScenario(name string) error {
	startTimestamp := time.Now().Unix()

	config, err := parseConfig()
	if err != nil {
		return err
	}
	scenario, err := selectScenario(name, config)

	if err != nil {
		return err
	}

	if scenario.Playbook != nil {
		err = runAnsiblePlaybook(scenario)
	} else if scenario.Script != nil {
		err = runScript(scenario)
	} else {
		err = errors.New(`Neither playbook nor script is specified`)
	}

	if err != nil {
		return err
	}

	endTimestamp := time.Now().Unix()
	dirName := fmt.Sprintf("toxic-runs/%s_%d", name, startTimestamp)

	err = os.Mkdir(dirName, 0755)

	if err != nil {
		return err
	}

	if err = grafana.GenerateImage(
		startTimestamp-scenario.Grafana.OffsetLeft,
		endTimestamp+scenario.Grafana.OffsetRight,
		scenario.Grafana.BaseUrl,
		dirName); err != nil {
		return err
	}

	file, err := os.Create(dirName + "/log.json")
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	defer file.Close()

	toxicLog := map[string]interface{}{
		"start": startTimestamp,
		"end":   endTimestamp,
		"name":  name,
	}

	jsonToxicLog, err := json.MarshalIndent(toxicLog, "", "  ")

	if err != nil {
		return err
	}

	file.Write(jsonToxicLog)

	log_file, err := os.OpenFile("toxic-runs/log.csv",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer log_file.Close()
	csv_log := fmt.Sprintf("%d,%d,%s\n", startTimestamp, endTimestamp, name)
	if _, err := log_file.WriteString(csv_log); err != nil {
		return err
	}

	return nil
}

func selectScenario(name string, config Config) (Scenario, error) {
	for _, scenario := range config.Scenarios {
		if scenario.Name == name {
			return scenario, nil
		}
	}
	return Scenario{}, errors.New("could not find such scenario")
}

func runAnsiblePlaybook(scenario Scenario) error {
	playbookCmd := &playbook.AnsiblePlaybookCmd{
		Playbooks: []string{"scenarios/playbooks/" + *scenario.Playbook},
		Options: &playbook.AnsiblePlaybookOptions{
			Inventory: "hosts",
			ExtraVars: map[string]interface{}{
				"timeout": scenario.Timeout,
			},
		},
		Exec: &execute.DefaultExecute{},
	}

	err := playbookCmd.Run(context.Background())
	if err != nil {
		return err
	}

	return nil
}

func runScript(scenario Scenario) error {
	cmd := exec.Command("python3", "scenarios/scripts/"+*scenario.Script)
	envString := fmt.Sprintf("TIMEOUT=%d", scenario.Timeout)
	cmd.Env = append(os.Environ(), envString)
	return cmd.Run()
}

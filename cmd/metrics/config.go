package metrics

import (
	"fmt"
	"os"

	"errors"

	"gopkg.in/yaml.v2"
)

type Queries struct {
	Queries []Query `yaml:"queries"`
}

type Query struct {
	Name        string `yaml:"name"`
	Query       string `yaml:"query"`
	Description string `yaml:"description"`
	From        int64  `yaml:"from"`
	To          int64  `yaml:"to"`
	Step        string `yaml:"step"`
}

func parseQueriesConfig() (Queries, error) {
	file, err := os.Open("configs/queries.yml")
	if err != nil {
		fmt.Printf("Error opening config file: %v\n", err)
		return Queries{}, err
	}
	defer file.Close()

	var queries Queries
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&queries); err != nil {
		fmt.Printf("Error decoding config file: %v\n", err)
		return Queries{}, err
	}
	return queries, nil
}

func SelectQuery(queries Queries, name string) (Query, error) {
	for _, query := range queries.Queries {
		if query.Name == name {
			return query, nil
		}
	}

	return Query{}, errors.New("There is no such query")
}

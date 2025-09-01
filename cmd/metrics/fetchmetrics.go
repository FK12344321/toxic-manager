package metrics

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"time"
)

type metricsDataResponse struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric map[string]string `json:"metric"`
			Values [][]interface{}   `json:"values"`
		} `json:"result"`
	} `json:"data"`
}

type Tags map[string]string

type metricsMetadataResponse struct {
	Status string `json:"status"`
	Data   []struct {
		Metric string `json:"metric"`
		Type   string `json:"type"`
		Help   string `json:"help"`
	}
}

func FetchMetrics(prometheusURL, queryName string) ([]Metric, error) {
	queries, err := parseQueriesConfig()
	if err != nil {
		return []Metric{}, fmt.Errorf("Error parsing queries config: %w", err)
	}
	query, err := SelectQuery(queries, queryName)
	if err != nil {
		return []Metric{}, fmt.Errorf("Error selecting query: %w", err)
	}

	start := time.Unix(query.From, 0)
	end := time.Unix(query.To, 0)
	metricsDataResponse, err := requestMetricsData(prometheusURL, query.Query, start, end, query.Step)
	if err != nil {
		return nil, err
	}

	metricsMetadataResponse, err := requestMetricsMetadata(prometheusURL)
	if err != nil {
		return nil, err
	}

	metricsMetadata := map[string]Metadata{}

	for _, metricMetadata := range metricsMetadataResponse.Data {
		var metadata Metadata
		metadata.Description = metricMetadata.Help
		metadata.Type = metricMetadata.Type
		metricsMetadata[metricMetadata.Metric] = metadata
	}

	var metrics []Metric = []Metric{}

	for _, metricResponse := range metricsDataResponse.Data.Result {
		var metric Metric
		metric.Name = metricResponse.Metric["__name__"]
		metric.Tags = metricResponse.Metric

		datapoints := []Datapoint{}

		for _, value := range metricResponse.Values {
			var datapoint Datapoint

			// timestamp, _ := strconv.Atoi(value[0].string())
			datapoint.Timestamp = int32(value[0].(float64))
			datapoint.Value = value[1].(string)
			datapoints = append(datapoints, datapoint)
		}

		metric.Timeseries = datapoints

		// var metricKey string = metric.Name
		// reg := regexp.MustCompile(`(_sum|_count|_max|_min)$`)
		// fixedMetricName := reg.ReplaceAllString(metric.Name, "")

		// if _, ok := metricsMetadataResponse.Data[metric.Name]; ok {
		// 	metricKey = metric.Name
		// } else if _, ok := metricsMetadataResponse.Data[fixedMetricName]; ok {
		// 	metricKey = fixedMetricName
		// } else {
		// 	fmt.Println("Could not match " + metric.Name)
		// 	continue
		// }

		// metadata := metricsMetadataResponse.Data[metricKey][0].(map[string]interface{})

		var ok bool
		metric.Metadata, ok = metricsMetadata[metric.Name]
		if !ok {
			metric.Metadata.Description = query.Description
		}
		metrics = append(metrics, metric)
	}

	// metricsJson, _ := json.MarshalIndent(metrics[1], "", "    ")
	// fmt.Println(metricsJson)

	return metrics, nil
}

func requestMetricsData(prometheusURL, query string, start time.Time, end time.Time, step string) (*metricsDataResponse, error) {
	prometheusResponse := metricsDataResponse{
		Status: "empty",
	}

	for start.Before(end) {
		from := start
		to := start.Add(time.Hour * 4)

		if end.Before(to) {
			to = end
		}

		params := url.Values{}
		params.Add("query", query)
		params.Add("start", strconv.Itoa(int(from.Unix())))
		params.Add("end", strconv.Itoa(int(to.Unix())))
		params.Add("step", step)

		queryURL := fmt.Sprintf(
			"%s/api/v1/query_range?%s",
			prometheusURL,
			params.Encode(),
		)

		resp, err := http.Get(queryURL)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch metrics: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
		}

		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response body: %w", err)
		}

		var newPrometheusResponse metricsDataResponse
		err = json.Unmarshal(body, &newPrometheusResponse)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal response: %w", err)
		}

		if prometheusResponse.Status == "empty" {
			prometheusResponse = newPrometheusResponse
			continue
		}

		for i, ro := range prometheusResponse.Data.Result {
			for _, rn := range newPrometheusResponse.Data.Result {
				if reflect.DeepEqual(ro.Metric, rn.Metric) {
					prometheusResponse.Data.Result[i].Values = append(ro.Values, rn.Values...)
					break
				}
			}
		}

		start = start.Add(time.Hour*4 + time.Second)
	}
	return &prometheusResponse, nil
}

func requestMetricsMetadata(prometheusURL string) (*metricsMetadataResponse, error) {
	queryURL := fmt.Sprintf("%s/api/v1/targets/metadata", prometheusURL)
	resp, err := http.Get(queryURL)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch metrics metadata: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var prometheusResponse metricsMetadataResponse
	err = json.Unmarshal(body, &prometheusResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &prometheusResponse, nil
}

// func saveMetricsToCSV(metrics *PrometheusResponse, filename string) error {
// 	file, err := os.Create(filename)
// 	if err != nil {
// 		return fmt.Errorf("failed to create file: %w", err)
// 	}
// 	defer file.Close()

// 	writer := csv.NewWriter(file)
// 	defer writer.Flush()

// 	header := []string{"Metric", "Labels", "Value", "Timestamp"}
// 	if err := writer.Write(header); err != nil {
// 		return fmt.Errorf("failed to write header: %w", err)
// 	}

// 	for _, result := range metrics.Data.Result {
// 		metricName := result.Metric["__name__"]
// 		labels := fmt.Sprintf("%v", result.Metric)
// 		value := fmt.Sprintf("%v", result.Value[1])
// 		timestamp := fmt.Sprintf("%v", result.Value[0])

// 		record := []string{metricName, labels, value, timestamp}
// 		if err := writer.Write(record); err != nil {
// 			return fmt.Errorf("failed to write record: %w", err)
// 		}
// 	}

// 	return nil
// }

// func loadAllPretixMetrics(start time.Time, end time.Time) {
// 	prometheusURL := "http://10.90.138.49:9090"
// 	query := `{job=~"pretix.*"}`
// 	metrics, err := fetchMetrics(prometheusURL, query)

// 	if err != nil {
// 		log.Fatalf("Error fetching metrics: %v", err)
// 	}

// 	// start := time.Now().Add(-24 * 15 * time.Hour)
// 	// end := time.Now()

// 	filename := fmt.Sprintf("all_metrics_%s.csv", time.Now().Format("20060102_150405"))
// 	err = saveMetricsToCSV(metrics, filename)
// 	if err != nil {
// 		log.Fatalf("Error saving metrics to CSV: %v", err)
// 	}

// 	fmt.Printf("Metrics saved to %s\n", filename)
// }

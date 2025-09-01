package metrics

type Metric struct {
	Name       string
	Metadata   Metadata
	Tags       map[string]string
	Timeseries []Datapoint
}

type Datapoint struct {
	Timestamp int32
	Value     string
}

type Metadata struct {
	Description string
	Type        string
}

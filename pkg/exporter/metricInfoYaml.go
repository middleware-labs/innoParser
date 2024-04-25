package exporter

// import (
// 	"gopkg.in/yaml.v2"
// )

type RateYaml struct {
	ValueType              string `yaml:"value_type"`
	InputType              string `yaml:"input_type"`
	Montonic               bool   `yaml:"monotonic"`
	AggregationTemporality string `yaml:"aggregation_temporality"`
}

func NewRateYaml(
	ismonotonic bool,
) *RateYaml {
	return &RateYaml{
		ValueType:              "int",
		InputType:              "string",
		Montonic:               ismonotonic,
		AggregationTemporality: "cummulative",
	}
}

type GaugeYaml struct {
	ValueType string `yaml:"value_type"`
}

func NewGaugeYaml() *GaugeYaml {
	return &GaugeYaml{
		ValueType: "int",
	}
}

type RateMetricInfoYaml struct {
	Enabled     bool     `yaml:"enabled"`
	Description string   `yaml:"description"`
	Unit        Unit     `yaml:"unit"`
	Sum         RateYaml `yaml:"sum"`
}

func NewRateMetricInfoYaml(description string, unit Unit, isMonotonic bool) *RateMetricInfoYaml {
	return &RateMetricInfoYaml{
		Enabled:     true,
		Unit:        unit,
		Description: description,
		Sum:         *NewRateYaml(isMonotonic),
	}
}

type GaugeMetricInfoYaml struct {
	Enabled     bool      `yaml:"enabled"`
	Description string    `yaml:"description"`
	Unit        Unit      `yaml:"unit"`
	Gauge       GaugeYaml `yaml:"gauge"`
	// gauge       GaugeYaml `yaml:"gauge"`
}

func NewGaugeMetricInfoYaml(description string, unit Unit) *GaugeMetricInfoYaml {
	return &GaugeMetricInfoYaml{
		Enabled:     true,
		Description: description,
		Unit:        unit,
		Gauge:       *NewGaugeYaml(),
		// gauge:       *NewGaugeYaml(),
	}
}

package observability

import (
	"fmt"

	"go.opentelemetry.io/otel/metric"
)

func GetCounter(entityName, methodName string) metric.Int64Counter {
	key := fmt.Sprintf("%s_%s_count", entityName, methodName)
	//reader := metric.NewManualReader()
	//metrics := metricdata.ResourceMetrics{}
	//err := reader.Collect(context.Background(), &metrics)
	count, _ := meter.Int64Counter(
		key,
		metric.WithDescription(fmt.Sprintf("Total count of HTTP requests for %s %s", entityName, methodName)),
		metric.WithUnit(fmt.Sprintf("{%s}", entityName)),
	)

	return count
}

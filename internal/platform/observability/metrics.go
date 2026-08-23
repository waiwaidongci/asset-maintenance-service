package observability

import (
	"fmt"
	"net/http"
)

type Counter struct{ value uint64 }

func (c *Counter) Add(delta uint64) { c.value += delta }
func (c *Counter) Load() uint64     { return c.value }

type Metrics struct {
	Requests Counter
	Errors   Counter
	Assets   Counter
	Plans    Counter
	Tasks    Counter
	Findings Counter
}

func (m *Metrics) Render(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "http_requests_total %d\nhttp_errors_total %d\nmaintenance_assets_total %d\nmaintenance_plans_total %d\nmaintenance_tasks_total %d\nmaintenance_findings_total %d\n", m.Requests.Load(), m.Errors.Load(), m.Assets.Load(), m.Plans.Load(), m.Tasks.Load(), m.Findings.Load())
}

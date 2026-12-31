// Package sqlmanager defines the bounded wire protocol shared by the web and
// the unprivileged site worker. It never takes SQL or a filesystem path.
package sqlmanager

type Filter struct { Column, Operator, Value string }
type Condition struct {
 Cases []Filter
 LogicalOperator string
}
type Change struct { Column, Kind, Text string }
type Query struct {
 TableName string
 Condition Condition
 Limit, Offset int
 Key string
 Keys []string
 Changes []Change
}
type Request struct {
 Command string
 Params Query
}
type Column struct {
 Name string `json:"name"`
 DataType string `json:"dataType"`
 PK int `json:"pk"`
}
type Cell struct {
 Kind string `json:"kind"`
 Text string `json:"text"`
 Editable bool `json:"editable"`
 Truncated bool `json:"truncated,omitempty"`
}
type Row struct {
 Key *string `json:"key"`
 Values map[string]Cell `json:"values"`
}
type TableInfo struct {
 Columns []Column `json:"columns"`
 Count int64 `json:"count"`
}
type Page struct {
 Rows []Row `json:"rows"`
 TableInfo TableInfo `json:"tableInfo"`
 HasMore bool `json:"hasMore"`
}

// Package sqlmanager defines the bounded wire protocol shared by the web and
// the unprivileged site worker. It never takes SQL or a filesystem path.
package sqlmanager

type Filter struct{ Column, Operator, Value string }
type Condition struct {
	Cases           []Filter
	LogicalOperator string
}
type Change struct {
	Column string `json:"column"`
	Kind   string `json:"kind"`
	Text   string `json:"text"`
}
type Query struct {
	TableName                               string
	Condition                               Condition
	Limit, Offset                           int
	Key                                     string
	Keys                                    []string
	Changes                                 []Change
	SchemaKey, NewName, ColumnName, Confirm string
	Definitions                             []Definition
	Records                                 [][]Change
}

// Definition accepts a small fixed type vocabulary and typed defaults, never SQL.
type Definition struct {
	Name, Type               string
	Primary, NotNull, Unique bool
	Default                  *Change
}

func IsWrite(command string) bool {
	switch command {
	case "UpdateRow", "DeleteRows", "CreateTable", "RenameTable", "AddColumn", "RenameColumn", "DropColumn", "DropTable", "InsertRows":
		return true
	}
	return false
}
func IsRead(command string) bool {
	return command == "ListTables" || command == "GetTable" || command == "ExportRows"
}

type Request struct {
	Command string
	Params  Query
}
type Column struct {
	Name     string `json:"name"`
	DataType string `json:"dataType"`
	PK       int    `json:"pk"`
}
type Cell struct {
	Kind      string `json:"kind"`
	Text      string `json:"text"`
	Editable  bool   `json:"editable"`
	Truncated bool   `json:"truncated,omitempty"`
}
type Row struct {
	Key    *string         `json:"key"`
	Values map[string]Cell `json:"values"`
}
type TableInfo struct {
	Columns   []Column `json:"columns"`
	Count     int64    `json:"count"`
	SchemaKey string   `json:"schemaKey,omitempty"`
	CanAlter  bool     `json:"canAlter"`
}
type Page struct {
	Rows      []Row     `json:"rows"`
	TableInfo TableInfo `json:"tableInfo"`
	HasMore   bool      `json:"hasMore"`
}

// Portable typed records. Integer, real and blob values remain strings.
type Export struct {
	Format     string     `json:"format"`
	Table      string     `json:"table"`
	Columns    []Column   `json:"columns"`
	Rows       [][]Change `json:"rows"`
	Offset     int        `json:"offset"`
	NextOffset int        `json:"nextOffset"`
	HasMore    bool       `json:"hasMore"`
}

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// QueryBuilder provides a fluent SQL query builder
type QueryBuilder struct {
	table       string
	selectCols  []string
	whereClauses []WhereClause
	orderBy     []OrderBy
	limit       int
	offset      int
	joins       []Join
	groupBy     []string
	having      string
	distinct    bool
	insertCols  []string
	insertVals  []interface{}
	updateSet   map[string]interface{}
	queryType   string // select, insert, update, delete
}

// WhereClause represents a WHERE condition
type WhereClause struct {
	Column   string
	Operator string
	Value    interface{}
	Logic    string // AND, OR
}

// OrderBy represents an ORDER BY clause
type OrderBy struct {
	Column string
	Desc   bool
}

// Join represents a JOIN clause
type Join struct {
	Type    string // INNER, LEFT, RIGHT
	Table   string
	On      string
}

// NewQuery creates a new query builder
func NewQuery() *QueryBuilder {
	return &QueryBuilder{
		selectCols: []string{},
		whereClauses: []WhereClause{},
		orderBy:    []OrderBy{},
		joins:      []Join{},
		groupBy:    []string{},
		updateSet:  make(map[string]interface{}),
		queryType:  "select",
	}
}

// Table sets the table name
func (q *QueryBuilder) Table(name string) *QueryBuilder {
	q.table = name
	return q
}

// Select specifies columns to select
func (q *QueryBuilder) Select(cols ...string) *QueryBuilder {
	q.queryType = "select"
	q.selectCols = append(q.selectCols, cols...)
	return q
}

// Distinct adds DISTINCT
func (q *QueryBuilder) Distinct() *QueryBuilder {
	q.distinct = true
	return q
}

// Where adds a WHERE clause
func (q *QueryBuilder) Where(column, operator string, value interface{}) *QueryBuilder {
	q.whereClauses = append(q.whereClauses, WhereClause{
		Column:   column,
		Operator: operator,
		Value:    value,
		Logic:    "AND",
	})
	return q
}

// OrWhere adds an OR WHERE clause  
func (q *QueryBuilder) OrWhere(column, operator string, value interface{}) *QueryBuilder {
	q.whereClauses = append(q.whereClauses, WhereClause{
		Column:   column,
		Operator: operator,
		Value:    value,
		Logic:    "OR",
	})
	return q
}

// WhereIn adds WHERE column IN (...) clause
func (q *QueryBuilder) WhereIn(column string, values []interface{}) *QueryBuilder {
	q.whereClauses = append(q.whereClauses, WhereClause{
		Column:   column,
		Operator: "IN",
		Value:    values,
		Logic:    "AND",
	})
	return q
}

// WhereNull adds WHERE column IS NULL
func (q *QueryBuilder) WhereNull(column string) *QueryBuilder {
	q.whereClauses = append(q.whereClauses, WhereClause{
		Column:   column,
		Operator: "IS NULL",
		Value:    nil,
		Logic:    "AND",
	})
	return q
}

// WhereBetween adds WHERE column BETWEEN val1 AND val2
func (q *QueryBuilder) WhereBetween(column string, val1, val2 interface{}) *QueryBuilder {
	q.whereClauses = append(q.whereClauses, WhereClause{
		Column:   column,
		Operator: "BETWEEN",
		Value:    []interface{}{val1, val2},
		Logic:    "AND",
	})
	return q
}

// Join adds an INNER JOIN
func (q *QueryBuilder) Join(table, on string) *QueryBuilder {
	q.joins = append(q.joins, Join{Type: "INNER", Table: table, On: on})
	return q
}

// LeftJoin adds a LEFT JOIN
func (q *QueryBuilder) LeftJoin(table, on string) *QueryBuilder {
	q.joins = append(q.joins, Join{Type: "LEFT", Table: table, On: on})
	return q
}

// RightJoin adds a RIGHT JOIN
func (q *QueryBuilder) RightJoin(table, on string) *QueryBuilder {
	q.joins = append(q.joins, Join{Type: "RIGHT", Table: table, On: on})
	return q
}

// GroupBy adds GROUP BY columns
func (q *QueryBuilder) GroupBy(cols ...string) *QueryBuilder {
	q.groupBy = append(q.groupBy, cols...)
	return q
}

// Having adds HAVING clause
func (q *QueryBuilder) Having(condition string) *QueryBuilder {
	q.having = condition
	return q
}

// OrderByAsc adds ORDER BY column ASC
func (q *QueryBuilder) OrderByAsc(column string) *QueryBuilder {
	q.orderBy = append(q.orderBy, OrderBy{Column: column, Desc: false})
	return q
}

// OrderByDesc adds ORDER BY column DESC
func (q *QueryBuilder) OrderByDesc(column string) *QueryBuilder {
	q.orderBy = append(q.orderBy, OrderBy{Column: column, Desc: true})
	return q
}

// Limit sets the LIMIT
func (q *QueryBuilder) Limit(n int) *QueryBuilder {
	q.limit = n
	return q
}

// Offset sets the OFFSET
func (q *QueryBuilder) Offset(n int) *QueryBuilder {
	q.offset = n
	return q
}

// Insert sets up an INSERT query
func (q *QueryBuilder) Insert(data map[string]interface{}) *QueryBuilder {
	q.queryType = "insert"
	for col, val := range data {
		q.insertCols = append(q.insertCols, col)
		q.insertVals = append(q.insertVals, val)
	}
	return q
}

// Update sets up an UPDATE query
func (q *QueryBuilder) Update(data map[string]interface{}) *QueryBuilder {
	q.queryType = "update"
	q.updateSet = data
	return q
}

// Delete sets up a DELETE query
func (q *QueryBuilder) Delete() *QueryBuilder {
	q.queryType = "delete"
	return q
}

// Build generates the SQL query string
func (q *QueryBuilder) Build() (string, []interface{}) {
	switch q.queryType {
	case "insert":
		return q.buildInsert()
	case "update":
		return q.buildUpdate()
	case "delete":
		return q.buildDelete()
	default:
		return q.buildSelect()
	}
}

func (q *QueryBuilder) buildSelect() (string, []interface{}) {
	var sql strings.Builder
	var params []interface{}
	paramIdx := 1

	// SELECT
	sql.WriteString("SELECT ")
	if q.distinct {
		sql.WriteString("DISTINCT ")
	}
	if len(q.selectCols) == 0 {
		sql.WriteString("*")
	} else {
		sql.WriteString(strings.Join(q.selectCols, ", "))
	}

	// FROM
	sql.WriteString(" FROM ")
	sql.WriteString(q.table)

	// JOINs
	for _, join := range q.joins {
		sql.WriteString(fmt.Sprintf(" %s JOIN %s ON %s", join.Type, join.Table, join.On))
	}

	// WHERE
	params, paramIdx = q.buildWhere(&sql, params, paramIdx)

	// GROUP BY
	if len(q.groupBy) > 0 {
		sql.WriteString(" GROUP BY ")
		sql.WriteString(strings.Join(q.groupBy, ", "))
	}

	// HAVING
	if q.having != "" {
		sql.WriteString(" HAVING ")
		sql.WriteString(q.having)
	}

	// ORDER BY
	if len(q.orderBy) > 0 {
		sql.WriteString(" ORDER BY ")
		orderParts := []string{}
		for _, o := range q.orderBy {
			dir := "ASC"
			if o.Desc {
				dir = "DESC"
			}
			orderParts = append(orderParts, fmt.Sprintf("%s %s", o.Column, dir))
		}
		sql.WriteString(strings.Join(orderParts, ", "))
	}

	// LIMIT & OFFSET
	if q.limit > 0 {
		sql.WriteString(fmt.Sprintf(" LIMIT %d", q.limit))
	}
	if q.offset > 0 {
		sql.WriteString(fmt.Sprintf(" OFFSET %d", q.offset))
	}

	return sql.String(), params
}

func (q *QueryBuilder) buildInsert() (string, []interface{}) {
	var sql strings.Builder

	sql.WriteString("INSERT INTO ")
	sql.WriteString(q.table)
	sql.WriteString(" (")
	sql.WriteString(strings.Join(q.insertCols, ", "))
	sql.WriteString(") VALUES (")

	placeholders := []string{}
	for i := range q.insertVals {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}
	sql.WriteString(strings.Join(placeholders, ", "))
	sql.WriteString(")")

	return sql.String(), q.insertVals
}

func (q *QueryBuilder) buildUpdate() (string, []interface{}) {
	var sql strings.Builder
	var params []interface{}
	paramIdx := 1

	sql.WriteString("UPDATE ")
	sql.WriteString(q.table)
	sql.WriteString(" SET ")

	setParts := []string{}
	for col, val := range q.updateSet {
		setParts = append(setParts, fmt.Sprintf("%s = $%d", col, paramIdx))
		params = append(params, val)
		paramIdx++
	}
	sql.WriteString(strings.Join(setParts, ", "))

	params, _ = q.buildWhere(&sql, params, paramIdx)

	return sql.String(), params
}

func (q *QueryBuilder) buildDelete() (string, []interface{}) {
	var sql strings.Builder
	var params []interface{}
	paramIdx := 1

	sql.WriteString("DELETE FROM ")
	sql.WriteString(q.table)

	params, _ = q.buildWhere(&sql, params, paramIdx)

	return sql.String(), params
}

func (q *QueryBuilder) buildWhere(sql *strings.Builder, params []interface{}, paramIdx int) ([]interface{}, int) {
	if len(q.whereClauses) == 0 {
		return params, paramIdx
	}

	sql.WriteString(" WHERE ")

	for i, w := range q.whereClauses {
		if i > 0 {
			sql.WriteString(fmt.Sprintf(" %s ", w.Logic))
		}

		switch w.Operator {
		case "IN":
			if vals, ok := w.Value.([]interface{}); ok {
				placeholders := []string{}
				for range vals {
					placeholders = append(placeholders, fmt.Sprintf("$%d", paramIdx))
					paramIdx++
				}
				sql.WriteString(fmt.Sprintf("%s IN (%s)", w.Column, strings.Join(placeholders, ", ")))
				params = append(params, vals...)
			}
		case "BETWEEN":
			if vals, ok := w.Value.([]interface{}); ok && len(vals) == 2 {
				sql.WriteString(fmt.Sprintf("%s BETWEEN $%d AND $%d", w.Column, paramIdx, paramIdx+1))
				params = append(params, vals[0], vals[1])
				paramIdx += 2
			}
		case "IS NULL":
			sql.WriteString(fmt.Sprintf("%s IS NULL", w.Column))
		case "IS NOT NULL":
			sql.WriteString(fmt.Sprintf("%s IS NOT NULL", w.Column))
		default:
			sql.WriteString(fmt.Sprintf("%s %s $%d", w.Column, w.Operator, paramIdx))
			params = append(params, w.Value)
			paramIdx++
		}
	}

	return params, paramIdx
}

// ToSQL returns just the SQL string (for display)
func (q *QueryBuilder) ToSQL() string {
	sql, _ := q.Build()
	return sql
}

// Server handles HTTP requests
type Server struct{}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/build" && r.Method == "POST":
		s.handleBuild(w, r)
	case path == "/api/examples" && r.Method == "GET":
		s.handleExamples(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleBuild(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Table   string                 `json:"table"`
		Type    string                 `json:"type"` // select, insert, update, delete
		Columns []string               `json:"columns"`
		Where   []map[string]interface{} `json:"where"`
		OrderBy []map[string]interface{} `json:"order_by"`
		Limit   int                    `json:"limit"`
		Offset  int                    `json:"offset"`
		Data    map[string]interface{} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	q := NewQuery().Table(input.Table)

	switch input.Type {
	case "insert":
		q.Insert(input.Data)
	case "update":
		q.Update(input.Data)
	case "delete":
		q.Delete()
	default:
		if len(input.Columns) > 0 {
			q.Select(input.Columns...)
		} else {
			q.Select("*")
		}
	}

	// Add WHERE clauses
	for _, w := range input.Where {
		col, _ := w["column"].(string)
		op, _ := w["operator"].(string)
		val := w["value"]
		q.Where(col, op, val)
	}

	// Add ORDER BY
	for _, o := range input.OrderBy {
		col, _ := o["column"].(string)
		desc, _ := o["desc"].(bool)
		if desc {
			q.OrderByDesc(col)
		} else {
			q.OrderByAsc(col)
		}
	}

	if input.Limit > 0 {
		q.Limit(input.Limit)
	}
	if input.Offset > 0 {
		q.Offset(input.Offset)
	}

	sql, params := q.Build()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"sql":    sql,
		"params": params,
	})
}

func (s *Server) handleExamples(w http.ResponseWriter, r *http.Request) {
	examples := []map[string]interface{}{}

	// Simple SELECT
	q1 := NewQuery().Table("users").Select("id", "name", "email")
	sql1, _ := q1.Build()
	examples = append(examples, map[string]interface{}{
		"name": "Simple SELECT",
		"sql":  sql1,
	})

	// SELECT with WHERE
	q2 := NewQuery().Table("users").Select("*").
		Where("status", "=", "active").
		Where("age", ">", 18)
	sql2, p2 := q2.Build()
	examples = append(examples, map[string]interface{}{
		"name":   "SELECT with WHERE",
		"sql":    sql2,
		"params": p2,
	})

	// SELECT with JOIN
	q3 := NewQuery().Table("posts").
		Select("posts.*", "users.name AS author").
		LeftJoin("users", "users.id = posts.author_id").
		OrderByDesc("created_at").
		Limit(10)
	sql3, _ := q3.Build()
	examples = append(examples, map[string]interface{}{
		"name": "SELECT with JOIN",
		"sql":  sql3,
	})

	// INSERT
	q4 := NewQuery().Table("users").
		Insert(map[string]interface{}{
			"name":  "John Doe",
			"email": "john@example.com",
		})
	sql4, p4 := q4.Build()
	examples = append(examples, map[string]interface{}{
		"name":   "INSERT",
		"sql":    sql4,
		"params": p4,
	})

	// UPDATE
	q5 := NewQuery().Table("users").
		Update(map[string]interface{}{"status": "inactive"}).
		Where("last_login", "<", "2024-01-01")
	sql5, p5 := q5.Build()
	examples = append(examples, map[string]interface{}{
		"name":   "UPDATE",
		"sql":    sql5,
		"params": p5,
	})

	// DELETE
	q6 := NewQuery().Table("sessions").Delete().
		Where("expires_at", "<", "NOW()")
	sql6, p6 := q6.Build()
	examples = append(examples, map[string]interface{}{
		"name":   "DELETE",
		"sql":    sql6,
		"params": p6,
	})

	json.NewEncoder(w).Encode(examples)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Query Builder</title>
<style>
body{font-family:Arial;max-width:900px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#9b59b6}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#9b59b6;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
pre{background:#0f3460;padding:15px;border-radius:8px;overflow-x:auto;white-space:pre-wrap}
.example{cursor:pointer;padding:10px;margin:5px 0;background:#0f3460;border-radius:5px}
.example:hover{background:#1a3a6e}
</style>
</head>
<body>
<h1>🔧 Go Query Builder</h1>
<div class="card">
<h3>📝 Build Query</h3>
<select id="type"><option value="select">SELECT</option><option value="insert">INSERT</option><option value="update">UPDATE</option><option value="delete">DELETE</option></select>
<input id="table" placeholder="Table name" value="users">
<input id="columns" placeholder="Columns (comma-separated)">
<input id="limit" type="number" placeholder="Limit">
<button onclick="buildQuery()">Build</button>
</div>
<div class="card">
<h3>📊 Result</h3>
<pre id="result">Build a query to see the result</pre>
</div>
<div class="card">
<h3>📚 Examples</h3>
<div id="examples"></div>
</div>
<script>
async function buildQuery(){
    const res=await fetch('/api/build',{
        method:'POST',
        headers:{'Content-Type':'application/json'},
        body:JSON.stringify({
            type:document.getElementById('type').value,
            table:document.getElementById('table').value,
            columns:document.getElementById('columns').value.split(',').filter(c=>c.trim()),
            limit:parseInt(document.getElementById('limit').value)||0
        })
    });
    const data=await res.json();
    document.getElementById('result').innerHTML='<strong>SQL:</strong>\n'+data.sql+
        (data.params?.length?'\n\n<strong>Params:</strong>\n'+JSON.stringify(data.params,null,2):'');
}
async function loadExamples(){
    const examples=await(await fetch('/api/examples')).json();
    document.getElementById('examples').innerHTML=examples.map(e=>
        '<div class="example" onclick="document.getElementById(\'result\').innerHTML=\''+e.sql.replace(/'/g,"\\'")+'\'">'+
        '<strong>'+e.name+'</strong><br><code>'+e.sql+'</code></div>'
    ).join('');
}
loadExamples();
</script>
</body>
</html>`)
}

func main() {
	server := NewServer()

	addr := ":8080"
	fmt.Println("🔧 Go Query Builder")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Examples:")
	
	// Print example queries
	q := NewQuery().Table("users").Select("*").
		Where("status", "=", "active").
		OrderByDesc("created_at").
		Limit(10)
	fmt.Printf("   %s\n", q.ToSQL())
	
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}

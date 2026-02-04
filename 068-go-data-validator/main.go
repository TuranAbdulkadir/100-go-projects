package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RuleType represents validation rule types
type RuleType string

const (
	RuleRequired  RuleType = "required"
	RuleType_     RuleType = "type"
	RuleMinLen    RuleType = "min_length"
	RuleMaxLen    RuleType = "max_length"
	RuleMin       RuleType = "min"
	RuleMax       RuleType = "max"
	RulePattern   RuleType = "pattern"
	RuleEmail     RuleType = "email"
	RuleEnum      RuleType = "enum"
	RuleCustom    RuleType = "custom"
)

// ValidationRule represents a validation rule
type ValidationRule struct {
	Type    RuleType    `json:"type"`
	Value   interface{} `json:"value,omitempty"`
	Message string      `json:"message,omitempty"`
}

// FieldSchema defines validation for a field
type FieldSchema struct {
	Name     string            `json:"name"`
	Type     string            `json:"type"` // string, number, boolean, array, object
	Required bool              `json:"required"`
	Rules    []*ValidationRule `json:"rules"`
}

// Schema defines validation schema
type Schema struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Fields      []*FieldSchema `json:"fields"`
	CreatedAt   time.Time      `json:"created_at"`
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// ValidationResult represents validation result
type ValidationResult struct {
	Valid  bool               `json:"valid"`
	Errors []*ValidationError `json:"errors,omitempty"`
	Data   map[string]interface{} `json:"data,omitempty"`
}

// DataValidator validates data against schemas
type DataValidator struct {
	schemas    map[string]*Schema
	mu         sync.RWMutex
	schemaID   int
	emailRegex *regexp.Regexp
}

// NewDataValidator creates a new validator
func NewDataValidator() *DataValidator {
	return &DataValidator{
		schemas:    make(map[string]*Schema),
		emailRegex: regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
	}
}

// CreateSchema creates a new validation schema
func (dv *DataValidator) CreateSchema(name, description string, fields []*FieldSchema) *Schema {
	dv.mu.Lock()
	defer dv.mu.Unlock()

	dv.schemaID++

	schema := &Schema{
		ID:          fmt.Sprintf("schema_%d", dv.schemaID),
		Name:        name,
		Description: description,
		Fields:      fields,
		CreatedAt:   time.Now(),
	}

	dv.schemas[schema.ID] = schema
	return schema
}

// Validate validates data against a schema
func (dv *DataValidator) Validate(schemaID string, data map[string]interface{}) *ValidationResult {
	dv.mu.RLock()
	schema, ok := dv.schemas[schemaID]
	dv.mu.RUnlock()

	if !ok {
		return &ValidationResult{
			Valid:  false,
			Errors: []*ValidationError{{Field: "_schema", Message: "Schema not found"}},
		}
	}

	return dv.validateAgainstSchema(schema, data)
}

// ValidateDirect validates data against inline schema
func (dv *DataValidator) ValidateDirect(fields []*FieldSchema, data map[string]interface{}) *ValidationResult {
	schema := &Schema{Fields: fields}
	return dv.validateAgainstSchema(schema, data)
}

func (dv *DataValidator) validateAgainstSchema(schema *Schema, data map[string]interface{}) *ValidationResult {
	errors := []*ValidationError{}

	for _, field := range schema.Fields {
		value, exists := data[field.Name]

		// Required check
		if field.Required && (!exists || value == nil || value == "") {
			errors = append(errors, &ValidationError{
				Field:   field.Name,
				Rule:    "required",
				Message: fmt.Sprintf("%s is required", field.Name),
			})
			continue
		}

		if !exists || value == nil {
			continue
		}

		// Type check
		if !dv.checkType(value, field.Type) {
			errors = append(errors, &ValidationError{
				Field:   field.Name,
				Rule:    "type",
				Message: fmt.Sprintf("%s must be of type %s", field.Name, field.Type),
				Value:   value,
			})
			continue
		}

		// Apply rules
		for _, rule := range field.Rules {
			if err := dv.applyRule(field.Name, value, rule); err != nil {
				errors = append(errors, err)
			}
		}
	}

	return &ValidationResult{
		Valid:  len(errors) == 0,
		Errors: errors,
		Data:   data,
	}
}

func (dv *DataValidator) checkType(value interface{}, expectedType string) bool {
	if value == nil {
		return true
	}

	switch expectedType {
	case "string":
		_, ok := value.(string)
		return ok
	case "number":
		switch value.(type) {
		case float64, int, int64, float32:
			return true
		}
		return false
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "array":
		v := reflect.ValueOf(value)
		return v.Kind() == reflect.Slice || v.Kind() == reflect.Array
	case "object":
		_, ok := value.(map[string]interface{})
		return ok
	}
	return true
}

func (dv *DataValidator) applyRule(fieldName string, value interface{}, rule *ValidationRule) *ValidationError {
	switch rule.Type {
	case RuleMinLen:
		if str, ok := value.(string); ok {
			minLen, _ := rule.Value.(float64)
			if len(str) < int(minLen) {
				return &ValidationError{
					Field:   fieldName,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}

	case RuleMaxLen:
		if str, ok := value.(string); ok {
			maxLen, _ := rule.Value.(float64)
			if len(str) > int(maxLen) {
				return &ValidationError{
					Field:   fieldName,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}

	case RuleMin:
		if num, ok := value.(float64); ok {
			min, _ := rule.Value.(float64)
			if num < min {
				return &ValidationError{
					Field:   fieldName,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}

	case RuleMax:
		if num, ok := value.(float64); ok {
			max, _ := rule.Value.(float64)
			if num > max {
				return &ValidationError{
					Field:   fieldName,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}

	case RulePattern:
		if str, ok := value.(string); ok {
			pattern, _ := rule.Value.(string)
			matched, _ := regexp.MatchString(pattern, str)
			if !matched {
				return &ValidationError{
					Field:   fieldName,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}

	case RuleEmail:
		if str, ok := value.(string); ok {
			if !dv.emailRegex.MatchString(str) {
				return &ValidationError{
					Field:   fieldName,
					Rule:    string(rule.Type),
					Message: "Invalid email format",
					Value:   value,
				}
			}
		}

	case RuleEnum:
		if allowed, ok := rule.Value.([]interface{}); ok {
			found := false
			for _, a := range allowed {
				if a == value {
					found = true
					break
				}
			}
			if !found {
				return &ValidationError{
					Field:   fieldName,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
	}

	return nil
}

// GetSchemas returns all schemas
func (dv *DataValidator) GetSchemas() []*Schema {
	dv.mu.RLock()
	defer dv.mu.RUnlock()

	result := make([]*Schema, 0, len(dv.schemas))
	for _, s := range dv.schemas {
		result = append(result, s)
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	validator *DataValidator
}

func NewServer(validator *DataValidator) *Server {
	return &Server{validator: validator}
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
	case path == "/api/schemas" && r.Method == "GET":
		s.handleListSchemas(w, r)
	case path == "/api/schemas" && r.Method == "POST":
		s.handleCreateSchema(w, r)
	case path == "/api/validate" && r.Method == "POST":
		s.handleValidate(w, r)
	case path == "/api/validate-direct" && r.Method == "POST":
		s.handleValidateDirect(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListSchemas(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.validator.GetSchemas())
}

func (s *Server) handleCreateSchema(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Fields      []*FieldSchema `json:"fields"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.validator.CreateSchema(input.Name, input.Description, input.Fields))
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		SchemaID string                 `json:"schema_id"`
		Data     map[string]interface{} `json:"data"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.validator.Validate(input.SchemaID, input.Data))
}

func (s *Server) handleValidateDirect(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Fields []*FieldSchema         `json:"fields"`
		Data   map[string]interface{} `json:"data"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.validator.ValidateDirect(input.Fields, input.Data))
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Data Validator</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#ff9800}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
textarea{width:100%%;height:120px;padding:10px;background:#0f3460;border:none;color:white;border-radius:5px;font-family:monospace}
button{padding:10px 20px;background:#ff9800;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.result{padding:15px;border-radius:5px;margin-top:15px}
.valid{background:#27ae60}.invalid{background:#e74c3c}
.error{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
</style>
</head>
<body>
<h1>✅ Go Data Validator</h1>
<div class="card">
<h3>📋 Test Validation</h3>
<p>Schema (JSON):</p>
<textarea id="schema">[{"name":"email","type":"string","required":true,"rules":[{"type":"email"}]},{"name":"age","type":"number","required":true,"rules":[{"type":"min","value":18,"message":"Must be 18+"}]},{"name":"name","type":"string","required":true,"rules":[{"type":"min_length","value":2}]}]</textarea>
<p>Data (JSON):</p>
<textarea id="data">{"email":"test@example.com","age":25,"name":"John"}</textarea>
<button onclick="validate()">Validate</button>
<div id="result"></div>
</div>
<script>
async function validate(){
    try{
        const fields=JSON.parse(document.getElementById('schema').value);
        const data=JSON.parse(document.getElementById('data').value);
        const res=await(await fetch('/api/validate-direct',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({fields,data})})).json();
        let html='<div class="result '+(res.valid?'valid':'invalid')+'"><strong>'+(res.valid?'✅ Valid':'❌ Invalid')+'</strong></div>';
        if(res.errors&&res.errors.length>0){
            html+=(res.errors||[]).map(e=>'<div class="error"><strong>'+e.field+'</strong>: '+e.message+'</div>').join('');
        }
        document.getElementById('result').innerHTML=html;
    }catch(e){
        document.getElementById('result').innerHTML='<div class="result invalid">Parse error: '+e.message+'</div>';
    }
}
</script>
</body>
</html>`)
}

func main() {
	validator := NewDataValidator()

	// Create sample schema
	validator.CreateSchema("User Registration", "User signup validation", []*FieldSchema{
		{Name: "email", Type: "string", Required: true, Rules: []*ValidationRule{{Type: RuleEmail}}},
		{Name: "password", Type: "string", Required: true, Rules: []*ValidationRule{{Type: RuleMinLen, Value: 8.0, Message: "Password must be at least 8 characters"}}},
		{Name: "age", Type: "number", Required: true, Rules: []*ValidationRule{{Type: RuleMin, Value: 18.0, Message: "Must be 18 or older"}}},
	})

	server := NewServer(validator)

	// Suppress unused warning
	_ = strconv.Itoa

	addr := ":8080"
	fmt.Println("✅ Go Data Validator")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET/POST /api/schemas     - List/Create")
	fmt.Println("   POST /api/validate        - Validate with schema")
	fmt.Println("   POST /api/validate-direct - Validate inline")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}

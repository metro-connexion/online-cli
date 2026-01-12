package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"text/tabwriter"

	"gopkg.in/yaml.v3"
)

// Format represents output format type
type Format string

const (
	FormatJSON  Format = "json"
	FormatTable Format = "table"
	FormatYAML  Format = "yaml"
)

// Formatter handles output formatting
type Formatter struct {
	format Format
	writer io.Writer
}

// NewFormatter creates a new output formatter
func NewFormatter(format string) *Formatter {
	f := Format(strings.ToLower(format))
	switch f {
	case FormatJSON, FormatTable, FormatYAML:
		// valid
	default:
		f = FormatTable
	}
	return &Formatter{
		format: f,
		writer: os.Stdout,
	}
}

// SetWriter sets the output writer
func (f *Formatter) SetWriter(w io.Writer) {
	f.writer = w
}

// Print formats and prints data based on the configured format
func (f *Formatter) Print(data interface{}) error {
	switch f.format {
	case FormatJSON:
		return f.printJSON(data)
	case FormatYAML:
		return f.printYAML(data)
	case FormatTable:
		return f.printTable(data)
	default:
		return f.printTable(data)
	}
}

// printJSON outputs data as JSON
func (f *Formatter) printJSON(data interface{}) error {
	encoder := json.NewEncoder(f.writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// printYAML outputs data as YAML
func (f *Formatter) printYAML(data interface{}) error {
	encoder := yaml.NewEncoder(f.writer)
	encoder.SetIndent(2)
	return encoder.Encode(data)
}

// printTable outputs data as a plain table with no decorations
func (f *Formatter) printTable(data interface{}) error {
	val := reflect.ValueOf(data)

	// Handle pointer
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	// Handle slice
	if val.Kind() == reflect.Slice {
		if val.Len() == 0 {
			fmt.Fprintln(f.writer, "No results found.")
			return nil
		}

		headers, rows := f.extractTableData(val)
		f.renderPlainTable(headers, rows)
		return nil
	}

	// Handle single struct
	if val.Kind() == reflect.Struct {
		headers, values := f.extractStructFields(val)
		for i, h := range headers {
			fmt.Fprintf(f.writer, "%s\t%s\n", h, values[i])
		}
		return nil
	}

	// Fallback to JSON for unknown types
	return f.printJSON(data)
}

// renderPlainTable renders a plain table with tabs, no ASCII decorations
func (f *Formatter) renderPlainTable(headers []string, rows [][]string) {
	w := tabwriter.NewWriter(f.writer, 0, 0, 2, ' ', 0)

	// Print header
	fmt.Fprintln(w, strings.Join(headers, "\t"))

	// Print rows
	for _, row := range rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}

	w.Flush()
}

// extractTableData extracts headers and rows from a slice of structs
func (f *Formatter) extractTableData(val reflect.Value) ([]string, [][]string) {
	var headers []string
	var rows [][]string

	if val.Len() == 0 {
		return headers, rows
	}

	firstElem := val.Index(0)
	if firstElem.Kind() == reflect.Ptr {
		firstElem = firstElem.Elem()
	}

	if firstElem.Kind() != reflect.Struct {
		return headers, rows
	}

	// Get headers
	t := firstElem.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		// Skip complex types
		switch field.Type.Kind() {
		case reflect.Slice, reflect.Map, reflect.Struct:
			if field.Type.String() != "time.Time" {
				continue
			}
		}
		name := field.Tag.Get("json")
		if name == "" || name == "-" {
			name = field.Name
		}
		name = strings.Split(name, ",")[0]
		headers = append(headers, strings.ToUpper(name))
	}

	// Get rows
	for i := 0; i < val.Len(); i++ {
		elem := val.Index(i)
		if elem.Kind() == reflect.Ptr {
			elem = elem.Elem()
		}

		var row []string
		for j := 0; j < t.NumField(); j++ {
			field := t.Field(j)
			if !field.IsExported() {
				continue
			}
			// Skip complex types
			switch field.Type.Kind() {
			case reflect.Slice, reflect.Map, reflect.Struct:
				if field.Type.String() != "time.Time" {
					continue
				}
			}
			row = append(row, fmt.Sprintf("%v", elem.Field(j).Interface()))
		}
		rows = append(rows, row)
	}

	return headers, rows
}

// extractStructFields extracts field names and values from a struct
func (f *Formatter) extractStructFields(val reflect.Value) ([]string, []string) {
	var headers []string
	var values []string

	if val.Kind() != reflect.Struct {
		return headers, values
	}

	t := val.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		name := field.Tag.Get("json")
		if name == "" || name == "-" {
			name = field.Name
		}
		name = strings.Split(name, ",")[0]

		fieldVal := val.Field(i)
		var valStr string

		switch field.Type.Kind() {
		case reflect.Slice:
			if fieldVal.Len() == 0 {
				valStr = ""
			} else {
				var items []string
				for j := 0; j < fieldVal.Len(); j++ {
					items = append(items, fmt.Sprintf("%v", fieldVal.Index(j).Interface()))
				}
				valStr = strings.Join(items, ", ")
			}
		case reflect.Map:
			valStr = fmt.Sprintf("%v", fieldVal.Interface())
		default:
			valStr = fmt.Sprintf("%v", fieldVal.Interface())
		}

		headers = append(headers, strings.ToUpper(name))
		values = append(values, valStr)
	}

	return headers, values
}

// PrintMessage prints a simple message
func (f *Formatter) PrintMessage(format string, args ...interface{}) {
	fmt.Fprintf(f.writer, format+"\n", args...)
}

// PrintError prints an error message
func (f *Formatter) PrintError(err error) {
	fmt.Fprintf(f.writer, "Error: %v\n", err)
}

// PrintSuccess prints a success message
func (f *Formatter) PrintSuccess(format string, args ...interface{}) {
	fmt.Fprintf(f.writer, format+"\n", args...)
}

// PrintWarning prints a warning message
func (f *Formatter) PrintWarning(format string, args ...interface{}) {
	fmt.Fprintf(f.writer, "Warning: "+format+"\n", args...)
}

// CustomTable allows printing a custom table with specified headers and rows
func (f *Formatter) CustomTable(headers []string, rows [][]string) {
	if f.format == FormatJSON {
		// Convert to maps for JSON output
		var result []map[string]string
		for _, row := range rows {
			m := make(map[string]string)
			for i, h := range headers {
				if i < len(row) {
					m[h] = row[i]
				}
			}
			result = append(result, m)
		}
		f.printJSON(result)
		return
	}

	if f.format == FormatYAML {
		var result []map[string]string
		for _, row := range rows {
			m := make(map[string]string)
			for i, h := range headers {
				if i < len(row) {
					m[h] = row[i]
				}
			}
			result = append(result, m)
		}
		f.printYAML(result)
		return
	}

	f.renderPlainTable(headers, rows)
}

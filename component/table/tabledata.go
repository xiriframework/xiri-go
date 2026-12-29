package table

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/xiriframework/xiri-go/component/core"
	"github.com/xiriframework/xiri-go/formatter"
	"github.com/xiriframework/xiri-go/response"
	"github.com/xuri/excelize/v2"
)

// TableDataResponse represents table data returned by AJAX table endpoints.
// Provides type-safe API for building table responses with optional fields, footer, and components.
//
// This is the new location for TableDataResponse. The old ui/component/table_data.go is deprecated.
//
// JSON format: {"data": [...], "fields": [...], "footer": {...}, "components": [...], "poll": 2000}
// CSV format: {"csv": "field1;field2\nval1;val2\n"}
// Excel format: {"excel": <binary bytes>}
type TableDataResponse struct {
	data          []map[string]any // Required - table rows
	fields        []map[string]any // Optional - field definitions if changed (for JSON output)
	fieldsForCSV  []map[string]any // Internal - field definitions for CSV/Excel headers (not exported to JSON)
	footer        map[string]any   // Optional - footer aggregations (sum, count)
	components    []core.Component // Optional - additional UI components
	outputType    OutputType       // Output type (Web, CSV, PDF, Excel)
	includeFields bool             // Whether to include fields in JSON output
	excelData     []byte           // Excel binary data (only populated for OutputExcel)
	totalCount    *int             // Optional - total record count for server-side pagination
	poll          *int             // Optional - auto-refresh poll interval in ms (Web output only)
}

// NewTableDataResponse creates a new TableDataResponse with the given row data and output type.
// This is the minimum required data for a table response.
//
// Usage:
//
//	td := table.NewTableDataResponse(rows, table.OutputWeb)
//	return wc.TableData(td)
func NewTableDataResponse(data []map[string]any, outputType OutputType) *TableDataResponse {
	// Ensure data is never nil - frontend expects array, not null
	if data == nil {
		data = make([]map[string]any, 0)
	}
	return &TableDataResponse{
		data:       data,
		fields:     nil,
		footer:     nil,
		components: make([]core.Component, 0),
		outputType: outputType,
	}
}

// WithFields sets the field definitions for the table.
// Use this when field definitions have changed and need to be sent to the frontend.
// This will include fields in the JSON output.
//
// Usage:
//
//	fields := []map[string]any{
//	    {"id": "name", "type": "text", "name": "Name"},
//	}
//	td.WithFields(fields)
func (td *TableDataResponse) WithFields(fields []map[string]any) *TableDataResponse {
	td.fields = fields
	td.includeFields = true
	return td
}

// withFieldsForCSV sets field definitions internally for CSV header generation only.
// These fields will NOT be included in JSON output.
// This is an internal method used by Table[T].ToTableDataResponse().
func (td *TableDataResponse) withFieldsForCSV(fields []map[string]any) *TableDataResponse {
	td.fieldsForCSV = fields
	return td
}

// WithFooter sets the footer aggregation data.
// Footer data typically contains sums or counts for numeric columns.
//
// Usage:
//
//	footer := map[string]any{
//	    "total": 1234.56,
//	    "count": 42,
//	}
//	td.WithFooter(footer)
func (td *TableDataResponse) WithFooter(footer map[string]any) *TableDataResponse {
	td.footer = footer
	return td
}

// WithTotalCount sets the total record count for server-side pagination.
// This is required when serverSide: true is enabled on the table.
// The totalCount is the total number of records matching the filter,
// not the number of records in the current page.
//
// Usage:
//
//	totalCount := dbm.Device.CountWithFilters(filters)
//	td.WithTotalCount(totalCount)
func (td *TableDataResponse) WithTotalCount(count int) *TableDataResponse {
	td.totalCount = &count
	return td
}

// WithPoll sets the auto-refresh poll interval (in milliseconds) for this response.
// While set (> 0), the frontend reloads the whole table after the given interval and
// shows a table-wide "auto-refresh active" indicator with a countdown. Omitting it
// (or passing 0) stops the polling on the next response.
//
// Use this when a background worker is still running for one of the returned rows:
//
//	td := tbl.ToTableDataResponse(ctx)
//	if jobsStillRunning {
//	    td.WithPoll(2000)
//	}
//	return wc.Data(td)
//
// The interval is only emitted for Web (JSON) output, never for CSV/Excel.
func (td *TableDataResponse) WithPoll(intervalMs int) *TableDataResponse {
	td.poll = &intervalMs
	return td
}

// AddComponent adds a UI component to be displayed alongside the table.
// Components are stored as Component objects and only rendered (Print()) when
// the final response is built. This allows translation to be applied correctly.
//
// Common use case: Adding MultiProgress components for statistics in admin tables.
//
// Usage:
//
//	td.AddComponent(component.NewMultiProgress("Statistics", 5, true, nil))
//	  .AddComponent(component.NewMultiProgress("More Stats", 5, true, nil))
func (td *TableDataResponse) AddComponent(comp core.Component) *TableDataResponse {
	if comp != nil {
		td.components = append(td.components, comp)
	}
	return td
}

// Print converts the TableDataResponse to the appropriate output format.
// Components are rendered using the provided translator function.
//
// Output format for OutputWeb (JSON):
//
//	{
//	  "data": [...],              // Always present
//	  "fields": [...],            // Only if WithFields() was called
//	  "footer": {...},            // Only if WithFooter() was called
//	  "components": [...]         // Only if AddComponent() was called
//	  "poll": 2000                // Only if WithPoll() was called (auto-refresh interval in ms)
//	}
//
// Output format for OutputCSV:
//
//	{
//	  "csv": "field1;field2\nval1;val2\n"
//	}
//
// Output format for OutputExcel:
//
//	{
//	  "excel": <binary bytes>
//	}
func (td *TableDataResponse) Print(ctx *core.UiContext) map[string]any {
	// Handle CSV output
	if td.outputType == OutputCSV {
		csvString := td.generateCSV(ctx)
		return map[string]any{
			"csv": csvString,
		}
	}

	// Handle Excel output
	if td.outputType == OutputExcel {
		excelBytes, err := td.generateExcel(ctx)
		if err != nil {
			// On error, return empty Excel data
			return map[string]any{
				"excel": []byte{},
			}
		}
		return map[string]any{
			"excel": excelBytes,
		}
	}

	// Handle regular JSON output (Web, PDF)
	response := map[string]any{
		"data": td.data,
	}

	// Add totalCount for server-side pagination
	if td.totalCount != nil {
		response["totalCount"] = *td.totalCount
	}

	// Add fields if set AND includeFields flag is true (field definitions changed)
	if td.includeFields && td.fields != nil && len(td.fields) > 0 {
		response["fields"] = td.fields
	}

	// Add footer if set
	if td.footer != nil && len(td.footer) > 0 {
		response["footer"] = td.footer
	}

	// Add poll interval if set (auto-refresh) — Web output only
	if td.poll != nil && *td.poll > 0 {
		response["poll"] = *td.poll
	}

	// Render components if any were added
	if len(td.components) > 0 {
		components := make([]map[string]any, 0, len(td.components))
		for _, comp := range td.components {
			printed := comp.Print(ctx)
			if printed != nil && len(printed) > 0 {
				components = append(components, printed)
			}
		}
		// Only add components array if there are actually rendered components
		if len(components) > 0 {
			response["components"] = components
		}
	}

	return response
}

// DataResponse returns a DataResult with the appropriate response type (JSON, CSV, or Excel).
// Table responses are NOT wrapped in {"data": ...} — they have their own top-level structure.
func (td *TableDataResponse) DataResponse(ctx *core.UiContext) response.DataResult {
	printed := td.Print(ctx)

	if csv, ok := printed["csv"].(string); ok {
		return response.NewCSVDataResult(csv)
	}
	if excel, ok := printed["excel"].([]byte); ok {
		return response.NewExcelDataResult(excel)
	}
	return response.DataResult{Type: response.ResponseJSON, Body: printed}
}

// nValues returns the per-line values of an N-field export value ([]string or []ExportNumber).
func nValues(v any) ([]any, bool) {
	switch s := v.(type) {
	case []string:
		out := make([]any, len(s))
		for i, x := range s {
			out[i] = x
		}
		return out, true
	case []ExportNumber:
		out := make([]any, len(s))
		for i, x := range s {
			out[i] = x
		}
		return out, true
	}
	return nil, false
}

// expandNFieldColumns expands []string/[]ExportNumber values from N-field formatters into separate columns.
// Missing values become nil (empty cell).
// For each field where any row contains such a value, it determines the maximum slice length
// and creates that many individual columns. The first column keeps the original field ID/name,
// subsequent columns get "_2", "_3" suffixes (e.g., "distance", "distance_2", "distance_3").
// expandNFieldColumns is a pure function: it never mutates the input data or
// fields, returning freshly built slices instead. This keeps repeated exports
// and concurrent Print() calls on the same TableDataResponse race-free.
func expandNFieldColumns(data []map[string]any, fields []map[string]any) ([]map[string]any, []map[string]any) {
	if len(fields) == 0 || len(data) == 0 {
		return data, fields
	}

	// Pass 1: Find maximum N for each field that has N-field values
	maxN := make(map[string]int)
	for _, row := range data {
		for key, val := range row {
			if vals, ok := nValues(val); ok && len(vals) >= maxN[key] {
				maxN[key] = len(vals)
			}
		}
	}

	if len(maxN) == 0 {
		return data, fields
	}

	// Pass 2: Expand field definitions
	expandedFields := make([]map[string]any, 0, len(fields))
	for _, fieldDef := range fields {
		fieldID, hasID := fieldDef["id"].(string)
		fieldName, _ := fieldDef["name"].(string)
		n, isNField := maxN[fieldID]
		if !hasID || !isNField || n <= 1 {
			expandedFields = append(expandedFields, fieldDef)
			continue
		}
		// Expand into N columns
		for i := range n {
			newDef := make(map[string]any, len(fieldDef))
			for k, v := range fieldDef {
				newDef[k] = v
			}
			if i != 0 {
				newDef["id"] = fmt.Sprintf("%s_%d", fieldID, i+1)
				newDef["name"] = fmt.Sprintf("%s %d", fieldName, i+1)
			}
			expandedFields = append(expandedFields, newDef)
		}
	}

	// Pass 3: Expand data rows into copies (never mutate the input rows)
	expandedData := make([]map[string]any, len(data))
	for idx, row := range data {
		newRow := make(map[string]any, len(row)+len(maxN))
		for k, v := range row {
			newRow[k] = v
		}
		for fieldID, n := range maxN {
			val, exists := row[fieldID]
			if !exists {
				continue
			}
			vals, ok := nValues(val)
			if !ok {
				continue
			}
			for i := range max(n, 1) {
				expandedID := fieldID
				if i > 0 {
					expandedID = fmt.Sprintf("%s_%d", fieldID, i+1)
				}
				newRow[expandedID] = nil
				if i < len(vals) {
					newRow[expandedID] = vals[i]
				}
			}
		}
		expandedData[idx] = newRow
	}

	return expandedData, expandedFields
}

// plainValue matches text that is just a number ("-12,50", "-1.234,56") or the "-" placeholder for empty values:
// no formula, so no guard needed.
// Keep in sync with protect() in xiri-ng table/export.ts.
var plainValue = regexp.MustCompile(`^(-|[+-]?[0-9][0-9.,]*)$`)

// sanitizeExportValue prevents formula injection in CSV exports.
// Prefixes values starting with dangerous characters (=, +, -, @, \t, \r, \n)
// with a single quote to prevent formula execution in spreadsheet applications.
// Plain numbers and a lone "-" stay as they are.
func sanitizeExportValue(s string) string {
	if plainValue.MatchString(s) {
		return s
	}
	if len(s) > 0 && (s[0] == '=' || s[0] == '+' || s[0] == '-' || s[0] == '@' || s[0] == '\t' || s[0] == '\r' || s[0] == '\n') {
		return "'" + s
	}
	return s
}

// csvNumber renders ExportNumber and native numbers without exponent or thousands separator,
// with a decimal comma if requested. Numbers are not formula-sanitized: "-12,50" must stay a number.
func csvNumber(value any, commaDecimal bool) (string, bool) {
	if nonFinite(value) {
		return "", false
	}
	var s string
	switch v := value.(type) {
	case ExportNumber:
		s = strconv.FormatFloat(v.Value, 'f', v.Decimals, 64)
	case float64:
		s = strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		s = strconv.FormatFloat(float64(v), 'f', -1, 32)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		s = fmt.Sprint(v)
	default:
		return "", false
	}
	if commaDecimal {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s, true
}

// nonFinite reports NaN/±Inf numbers; they are exported as (formula-sanitized) text.
func nonFinite(value any) bool {
	var f float64
	switch v := value.(type) {
	case ExportNumber:
		f = v.Value
	case float64:
		f = v
	case float32:
		f = float64(v)
	default:
		return false
	}
	return math.IsNaN(f) || math.IsInf(f, 0)
}

// generateCSV creates a CSV string from the table data.
// Uses semicolon (;) delimiter for Excel compatibility.
// Only includes fields that are marked as CSV-enabled.
func (td *TableDataResponse) generateCSV(ctx *core.UiContext) string {
	fieldsToUse := td.fieldsForCSV
	if fieldsToUse == nil {
		fieldsToUse = td.fields
	}
	data, fieldsToUse := expandNFieldColumns(td.data, fieldsToUse)

	buf := new(bytes.Buffer)
	buf.WriteString("\xEF\xBB\xBF") // UTF-8 BOM: Excel otherwise opens the file as ANSI
	writer := csv.NewWriter(buf)
	commaDecimal := formatter.UsesCommaDecimal(ctx.SafeLocale())
	writer.Comma = ';' // Semicolon separator for Excel compatibility (European locale)

	// If no data, return empty CSV
	if len(data) == 0 {
		return ""
	}

	// Build field ID to name mapping from field definitions
	fieldIDToName := make(map[string]string)
	fieldIDsOrdered := make([]string, 0)

	if fieldsToUse != nil && len(fieldsToUse) > 0 {
		// Use field definitions to get proper order and names
		for _, fieldDef := range fieldsToUse {
			fieldID, hasID := fieldDef["id"].(string)
			fieldName, hasName := fieldDef["name"].(string)
			if hasID && hasName {
				fieldIDToName[fieldID] = fieldName
				fieldIDsOrdered = append(fieldIDsOrdered, fieldID)
			}
		}
	}

	// Fallback: if no field definitions, use keys from first row
	if len(fieldIDsOrdered) == 0 {
		firstRow := data[0]
		for fieldID := range firstRow {
			fieldIDsOrdered = append(fieldIDsOrdered, fieldID)
			fieldIDToName[fieldID] = fieldID // Use ID as name
		}
	}

	// Write header row with field names (translated), sanitized against formula injection
	headerRow := make([]string, len(fieldIDsOrdered))
	for i, fieldID := range fieldIDsOrdered {
		if name, ok := fieldIDToName[fieldID]; ok {
			headerRow[i] = sanitizeExportValue(name)
		} else {
			headerRow[i] = sanitizeExportValue(fieldID)
		}
	}
	if err := writer.Write(headerRow); err != nil {
		return fmt.Sprintf("Error writing CSV header: %v", err)
	}

	// Write data rows
	for _, rowData := range data {
		row := make([]string, len(fieldIDsOrdered))
		for i, fieldID := range fieldIDsOrdered {
			// Convert value to string
			value := rowData[fieldID]
			if value == nil {
				row[i] = ""
				continue
			}

			// Handle array values (e.g., [display, value] from formatters)
			if arr, ok := value.([]interface{}); ok && len(arr) > 0 {
				// For CSV, use the display value (first element)
				value = arr[0]
			}
			if num, ok := csvNumber(value, commaDecimal); ok {
				row[i] = num
				continue
			}
			if num, ok := value.(ExportNumber); ok { // NaN/±Inf
				value = num.Value
			}
			row[i] = sanitizeExportValue(fmt.Sprintf("%v", value))
		}

		if err := writer.Write(row); err != nil {
			return fmt.Sprintf("Error writing CSV row: %v", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Sprintf("Error flushing CSV writer: %v", err)
	}

	return buf.String()
}

// generateExcel creates an Excel (.xlsx) file from the table data.
// Uses excelize library to create a properly formatted Excel workbook.
// Only includes fields that are marked as CSV-enabled (same logic as CSV).
func (td *TableDataResponse) generateExcel(ctx *core.UiContext) ([]byte, error) {
	fieldsToUse := td.fieldsForCSV
	if fieldsToUse == nil {
		fieldsToUse = td.fields
	}
	data, fieldsToUse := expandNFieldColumns(td.data, fieldsToUse)

	// If no data, return empty Excel file
	if len(data) == 0 {
		f := excelize.NewFile()
		defer f.Close()
		buf, err := f.WriteToBuffer()
		if err != nil {
			return nil, fmt.Errorf("error creating empty Excel file: %w", err)
		}
		return buf.Bytes(), nil
	}

	// Create new Excel file
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Sheet1"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, fmt.Errorf("error creating Excel sheet: %w", err)
	}
	f.SetActiveSheet(index)

	// Build field ID to name mapping from field definitions
	fieldIDToName := make(map[string]string)
	fieldIDsOrdered := make([]string, 0)

	if fieldsToUse != nil && len(fieldsToUse) > 0 {
		// Use field definitions to get proper order and names
		for _, fieldDef := range fieldsToUse {
			fieldID, hasID := fieldDef["id"].(string)
			fieldName, hasName := fieldDef["name"].(string)
			if hasID && hasName {
				fieldIDToName[fieldID] = fieldName
				fieldIDsOrdered = append(fieldIDsOrdered, fieldID)
			}
		}
	}

	// Fallback: if no field definitions, use keys from first row
	if len(fieldIDsOrdered) == 0 {
		firstRow := data[0]
		for fieldID := range firstRow {
			fieldIDsOrdered = append(fieldIDsOrdered, fieldID)
			fieldIDToName[fieldID] = fieldID // Use ID as name
		}
	}

	// Write header row with field names. No formula guard: an xlsx string cell is never a formula,
	// a "'" prefix would only show up in the value.
	for colIdx, fieldID := range fieldIDsOrdered {
		cellName, err := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err != nil {
			return nil, fmt.Errorf("error getting cell name for header: %w", err)
		}
		name := fieldIDToName[fieldID]
		if name == "" {
			name = fieldID
		}
		if err := f.SetCellValue(sheetName, cellName, name); err != nil {
			return nil, fmt.Errorf("error writing header cell: %w", err)
		}
	}

	// Write data rows
	numStyles := map[int]int{} // decimals -> style ID
	for rowIdx, rowData := range data {
		excelRow := rowIdx + 2 // Excel rows are 1-indexed, +1 for header
		for colIdx, fieldID := range fieldIDsOrdered {
			cellName, err := excelize.CoordinatesToCellName(colIdx+1, excelRow)
			if err != nil {
				return nil, fmt.Errorf("error getting cell name for data: %w", err)
			}

			// Get value
			value := rowData[fieldID]
			if value == nil {
				continue // Leave cell empty
			}

			// Handle array values (e.g., [display, value] from formatters)
			if arr, ok := value.([]interface{}); ok && len(arr) > 0 {
				// For Excel, use the display value (first element)
				value = arr[0]
			}

			if nonFinite(value) {
				if num, ok := value.(ExportNumber); ok {
					value = num.Value
				}
				value = fmt.Sprint(value)
			}

			// Numbers become numeric cells; ExportNumber also gets a number format
			if num, ok := value.(ExportNumber); ok {
				if err := f.SetCellFloat(sheetName, cellName, num.Value, -1, 64); err != nil {
					return nil, fmt.Errorf("error writing data cell: %w", err)
				}
				style, ok := numStyles[num.Decimals]
				if !ok {
					numFmt := "#,##0"
					if num.Decimals > 0 {
						numFmt += "." + strings.Repeat("0", num.Decimals)
					}
					if style, err = f.NewStyle(&excelize.Style{CustomNumFmt: &numFmt}); err != nil {
						return nil, fmt.Errorf("error creating number style: %w", err)
					}
					numStyles[num.Decimals] = style
				}
				if err := f.SetCellStyle(sheetName, cellName, cellName, style); err != nil {
					return nil, fmt.Errorf("error styling data cell: %w", err)
				}
				continue
			}

			// Write cell value (strings stay string cells, never formulas)
			if err := f.SetCellValue(sheetName, cellName, value); err != nil {
				return nil, fmt.Errorf("error writing data cell: %w", err)
			}
		}
	}

	// Auto-size columns based on content
	for colIdx, fieldID := range fieldIDsOrdered {
		maxWidth := float64(10) // Minimum width

		// Check header width
		headerName := fieldIDToName[fieldID]
		if headerName == "" {
			headerName = fieldID
		}
		headerWidth := float64(len(headerName)) * 1.2
		if headerWidth > maxWidth {
			maxWidth = headerWidth
		}

		// Check data values in this column
		for _, rowData := range data {
			value := rowData[fieldID]
			if value == nil {
				continue
			}

			// Handle array values
			if arr, ok := value.([]interface{}); ok && len(arr) > 0 {
				value = arr[0]
			}

			// Convert to string and measure
			valueStr, isNum := csvNumber(value, false)
			if !isNum {
				valueStr = fmt.Sprintf("%v", value)
			}
			valueWidth := float64(len(valueStr)) * 1.2
			if valueWidth > maxWidth {
				maxWidth = valueWidth
			}
		}

		// Cap at maximum width
		if maxWidth > 50 {
			maxWidth = 50
		}

		// Set column width (columns are 1-indexed)
		colName, err := excelize.ColumnNumberToName(colIdx + 1)
		if err != nil {
			continue // Skip on error, don't fail entire export
		}
		if err := f.SetColWidth(sheetName, colName, colName, maxWidth); err != nil {
			continue // Skip on error, don't fail entire export
		}
	}

	// Write to buffer
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("error writing Excel to buffer: %w", err)
	}

	return buf.Bytes(), nil
}
